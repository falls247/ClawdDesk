"""Clawd Desk v2 local hook installer and relay. Python 3.9+."""
import sys,os,json,hashlib,subprocess,shlex,tempfile,shutil,datetime
from pathlib import Path
script=Path(__file__).resolve()
exe=script.with_name('ClawdDesk.exe')
def event(data):
    e=data.get("hook_event_name")
    if e=="PostToolUse":
        result=data.get("tool_response")
        if isinstance(result,dict) and (result.get("isError") is True or result.get("exit_code",0) not in (None,0,"0") or result.get("success") is False):
            return "error"
        return None
    return {"UserPromptSubmit":"start","Stop":"done","StopFailure":"error","PostToolUseFailure":"error","SessionEnd":"end"}.get(e)
def relay(agent):
    data=json.load(sys.stdin)
    action=event(data)
    if not action:return
    sid=hashlib.sha256((agent+str(data.get("session_id") or data.get("thread_id") or "local")).encode()).hexdigest()[:8]
    subprocess.run([str(exe),"--event",action,sid],stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,timeout=3)
def config(agent):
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
    if not install and 'hooks' not in obj:return
    hooks=obj.setdefault('hooks',{})
    args=[sys.executable,str(script),'--clawd-desk-v2',agent]
    if os.name=='nt':
        if any(any(c in a for c in '%!$"\u0060&|<>^;') for a in args):raise ValueError('単純なパスに展開して実行')
        cmd=' '.join('"'+a.replace('\\','/')+'"' if ' ' in a or '(' in a or ')' in a else a.replace('\\','/') for a in args)
    else:cmd=shlex.join(args)
    events=['UserPromptSubmit','Stop','SessionEnd']+(['StopFailure','PostToolUseFailure'] if agent=='claude' else ['PostToolUse'])
    for e in events:
        groups=hooks.get(e,[])
        if not isinstance(groups,list):raise ValueError(e)
        clean=[]
        for group in groups:
            entries=group.get("hooks",[])
            keep=[v for v in entries if not (v.get('type')=='command' and v.get('command','').endswith(' --clawd-desk-v2 '+agent))]
            if len(keep)==len(entries):clean.append(group)
            elif keep:clean.append(dict(group,hooks=keep))
        if install:clean.append({"hooks":[{"type":"command","command":cmd,"timeout":5}]})
        if clean:hooks[e]=clean
        elif groups:hooks.pop(e,None)
    if original==json.dumps(obj):print("変更なし",p);return
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():
        backup=p.with_name(p.name+'.clawd-'+datetime.datetime.now().strftime('%Y%m%d-%H%M%S-%f')+'.bak')
        shutil.copy2(p,backup);print("バックアップ",backup)
    with tempfile.NamedTemporaryFile(dir=p.parent,delete=False) as f:
        f.write((json.dumps(obj,ensure_ascii=False,indent=2)+'\n').encode())
    if p.exists() and p.read_bytes()!=raw:raise ValueError("設定が途中で変更されたため中断")
    os.replace(f.name,p);print("更新",p)
if __name__=='__main__':
    if len(sys.argv)==3 and sys.argv[1]=='--clawd-desk-v2':
        try:relay(sys.argv[2])
        except Exception:pass
    elif len(sys.argv)==3 and sys.argv[1] in ('install','remove') and sys.argv[2] in ('claude','codex','both'):
        if sys.argv[1]=='install' and not exe.exists():raise SystemExit("ClawdDesk.exe と同じ場所で実行")
        for agent in (['claude','codex'] if sys.argv[2]=='both' else [sys.argv[2]]):update(agent,sys.argv[1]=='install')
    else:print('python hooks.py install|remove claude|codex|both')
