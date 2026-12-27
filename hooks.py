"""Clawd Desk local hook installer and relay. Python 3.9+."""
import sys,os,json,hashlib,subprocess,shlex,tempfile,shutil,datetime
from pathlib import Path
script=Path(__file__).resolve()
MARK='--clawd-desk'
LEGACY=('--clawd-desk-v2',)
def find_exe():
    # 配布ZIPでは同じフォルダー、リポジトリでは build.bat / scripts/test.sh の出力先 release\
    for p in (script.with_name('ClawdDesk.exe'),script.parent/'release'/'ClawdDesk.exe'):
        if p.is_file():return p
    return None
def event(data,agent='codex'):
    if agent=='agy':
        e=data.get('hookEventName')
        if e in ('SessionStart','PreInvocation'):return 'start'
        if e=='PostToolUse':return 'error' if data.get('error') else 'start'
        if e=='Stop':
            if data.get('fullyIdle') is False or data.get('continuationActive') is True:return None
            reason=data.get('terminationReason')
            if reason=='ERROR':return 'error'
            if reason=='USER_CANCELED':return 'end'
            return 'done' if reason=='NO_TOOL_CALL' else None
        return None
    e=data.get("hook_event_name")
    if e=="PostToolUse":
        # 作業中の延長（Go側の期限を更新）。Codexは明示的な失敗情報があれば失敗扱い
        result=data.get("tool_response")
        if agent=='codex' and isinstance(result,dict) and (result.get("isError") is True or result.get("exit_code",0) not in (None,0,"0") or result.get("success") is False):
            return "error"
        return "start"
    if e=="Notification":
        # Claude Code: 入力待ちが続いたら作業中を解除（中断時は Stop が来ないため）
        return "end" if data.get("notification_type")=="idle_prompt" else None
    return {"UserPromptSubmit":"start","Stop":"done","StopFailure":"error","PostToolUseFailure":"error","SessionEnd":"end","Interrupt":"end"}.get(e)
def shield():
    # CLI終了時の Ctrl+C 連打や端末クローズで中継が途中で殺され、作業中が残るのを防ぐ
    import signal
    for n in ('SIGINT','SIGBREAK','SIGHUP'):
        if hasattr(signal,n):
            try:signal.signal(getattr(signal,n),signal.SIG_IGN)
            except (OSError,ValueError):pass
    if os.name=='nt':
        try:
            import ctypes
            ctypes.windll.kernel32.SetConsoleCtrlHandler(None,True)
        except Exception:pass
def relay(agent):
    data=json.load(sys.stdin.buffer if agent=='codex' else sys.stdin)
    action=event(data,agent)
    exe=find_exe()
    if not action or not exe:return
    sid=hashlib.sha256((agent+str(data.get("conversationId") or data.get("session_id") or data.get("thread_id") or "local")).encode()).hexdigest()[:8]
    subprocess.run([str(exe),"--event",action,sid],stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,timeout=3)
def own(entry,agent):
    if not isinstance(entry,dict) or entry.get('type')!='command':return False
    cmd=entry.get('command','')
    return isinstance(cmd,str) and any(cmd.endswith(' '+m+' '+agent) for m in (MARK,)+LEGACY)
def events(agent):
    """登録するイベントと matcher。"""
    if agent=='claude':
        return {'UserPromptSubmit':None,'Stop':None,'StopFailure':None,'PostToolUse':None,'PostToolUseFailure':None,'SessionEnd':None,'Notification':'idle_prompt'}
    return {'UserPromptSubmit':None,'Stop':None,'PostToolUse':None,'SessionEnd':None,'Interrupt':None}
def config(agent):
    if agent=='agy':return Path.home()/'.gemini'/'config'/'hooks.json'
    if agent=='claude':return Path(os.environ.get('CLAUDE_CONFIG_DIR') or Path.home()/'.claude')/'settings.json'
    return Path(os.environ.get('CODEX_HOME') or Path.home()/'.codex')/'hooks.json'
def unique(pairs):
    out={}
    for k,v in pairs:
        if k in out:raise ValueError("重複キーのため中断 "+k)
        out[k]=v
    return out
def update(agent,install):
    p=config(agent)
    if p.is_symlink():raise ValueError("リンク先の変更を防ぐため中断 "+str(p))
    raw=p.read_bytes() if p.exists() else b'{}'
    obj=json.loads(raw.decode('utf-8-sig'),object_pairs_hook=unique)
    original=json.dumps(obj)
    args=[sys.executable,str(script),MARK,agent]
    if os.name=='nt' and agent=='codex':
        # Codex は Windows のフックを PowerShell で実行する。
        paths=["'" + a.replace("'", "''") + "'" for a in args[:2]]
        cmd=' '.join(['&',*paths,MARK,agent])
    elif os.name=='nt':
        if any(any(c in a for c in '%!$"\u0060&|<>^;') for a in args):raise ValueError('単純なパスに展開して実行')
        cmd=' '.join('"'+a.replace('\\','/')+'"' if ' ' in a or '(' in a or ')' in a else a.replace('\\','/') for a in args)
    else:cmd=shlex.join(args)
    if agent=='agy':
        existing=obj.get('clawddesk')
        if existing is not None:
            if not isinstance(existing,dict) or not any(own(entry,agent) for value in existing.values() if isinstance(value,list) for item in value if isinstance(item,dict) for entry in (item.get('hooks',[]) if isinstance(item.get('hooks'),list) else [item])):
                raise ValueError('clawddesk hook already exists and is not managed by ClawdDesk')
        if install:
            entry={'type':'command','command':cmd,'timeout':5}
            obj['clawddesk']={'SessionStart':[entry], 'PreInvocation':[entry], 'PostToolUse':[{'matcher':'*','hooks':[entry]}], 'Stop':[entry]}
        else:obj.pop('clawddesk',None)
    else:
        if not install and 'hooks' not in obj:return
        hooks=obj.setdefault('hooks',{})
        update_groups(hooks,agent,install,cmd)
    if original==json.dumps(obj):print("変更なし",p);return
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():
        backup=p.with_name(p.name+'.clawd-'+datetime.datetime.now().strftime('%Y%m%d-%H%M%S-%f')+'.bak')
        shutil.copy2(p,backup);print("バックアップ",backup)
    with tempfile.NamedTemporaryFile(dir=p.parent,delete=False) as f:
        f.write((json.dumps(obj,ensure_ascii=False,indent=2)+'\n').encode())
    if p.exists() and p.read_bytes()!=raw:raise ValueError("設定が途中で変更されたため中断")
    os.replace(f.name,p);print("更新",p)
def update_groups(hooks,agent,install,cmd):
    wanted=events(agent)
    # 旧版（--clawd-desk-v2）や今は登録しないイベントに残った自分のフックも掃除する
    for e in list(hooks)+[k for k in wanted if k not in hooks]:
        groups=hooks.get(e,[])
        if not isinstance(groups,list):
            if e in wanted:raise ValueError(e)
            continue
        entry=None
        if install and e in wanted:
            timeout=3 if agent=='codex' and e in ('SessionEnd','Interrupt') else 5
            entry={"type":"command","command":cmd,"timeout":timeout}
        clean=[]
        for group in groups:
            entries=group.get("hooks",[]) if isinstance(group,dict) else []
            keep=[v for v in entries if not own(v,agent)]
            if len(keep)==len(entries):clean.append(group)
            elif agent=='codex' and entry and group.get('matcher')==wanted[e]:
                # Codex の信頼状態はグループとハンドラーの位置に紐づく。
                index=next(i for i,v in enumerate(entries) if own(v,agent))
                keep.insert(index,entry)
                clean.append(dict(group,hooks=keep))
                entry=None
            elif keep:clean.append(dict(group,hooks=keep))
        if entry:
            g={"hooks":[entry]}
            if wanted[e]:g={"matcher":wanted[e],**g}
            clean.append(g)
        if clean:hooks[e]=clean
        elif groups:hooks.pop(e,None)
if __name__=='__main__':
    if len(sys.argv)==3 and sys.argv[1] in (MARK,)+LEGACY:
        shield()
        try:relay(sys.argv[2])
        except Exception:pass
        finally:
            if sys.argv[2]=='agy':print('{}')
    elif len(sys.argv)==3 and sys.argv[1] in ('install','remove') and sys.argv[2] in ('claude','codex','agy','all'):
        if sys.argv[1]=='install' and not find_exe():
            raise SystemExit("ClawdDesk.exe が見つからない。次のどちらかに置いてから実行: "+str(script.with_name('ClawdDesk.exe'))+" / "+str(script.parent/'release'/'ClawdDesk.exe'))
        for agent in (['claude','codex','agy'] if sys.argv[2]=='all' else [sys.argv[2]]):update(agent,sys.argv[1]=='install')
    else:print('python hooks.py install|remove claude|codex|agy|all')
