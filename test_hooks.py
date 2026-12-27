import tempfile,os,json,sys,subprocess,shlex
from pathlib import Path
from unittest.mock import patch
import hooks
with tempfile.TemporaryDirectory(prefix='desk test ') as root:
 with patch.object(Path,'home',return_value=Path(root)):
  p=hooks.config('agy');p.parent.mkdir(parents=True)
  orig={'other':{'enabled':False}}
  p.write_text(json.dumps(orig))
  hooks.update('agy',True);first=p.read_bytes();hooks.update('agy',True);assert p.read_bytes()==first
  data=json.loads(first);a=data['clawddesk']
  assert set(a)=={'SessionStart','PreInvocation','PostToolUse','Stop'}
  assert a['PostToolUse'][0]['matcher']=='*' and a['PostToolUse'][0]['hooks'][0]['type']=='command'
  assert all(a[e][0]['type']=='command' and 'matcher' not in a[e][0] for e in ('SessionStart','PreInvocation','Stop'))
  hooks.update('agy',False);assert json.loads(p.read_text())==orig
  p.write_text(json.dumps({'clawddesk':{'enabled':False}}))
  try:hooks.update('agy',True);assert False
  except ValueError:pass
 for data,target in [({'hookEventName':'SessionStart'},'start'),({'hookEventName':'PreInvocation'},'start'),({'hookEventName':'PostToolUse'},'start'),({'hookEventName':'PostToolUse','error':'failed'},'error'),({'hookEventName':'Stop','terminationReason':'ERROR'},'error'),({'hookEventName':'Stop','terminationReason':'USER_CANCELED'},'end'),({'hookEventName':'Stop','terminationReason':'NO_TOOL_CALL'},'done'),({'hookEventName':'Stop','fullyIdle':False},None),({'hookEventName':'Stop','continuationActive':True},None)]:
  assert hooks.event(data,'agy')==target
 with patch('subprocess.run') as run,patch.object(hooks,'find_exe',return_value=Path('ClawdDesk.exe')),patch('json.load',return_value={'conversationId':'private','hookEventName':'PreInvocation'}):
  hooks.relay('agy');assert run.call_args.args[0][2]=='start' and 'private' not in str(run.call_args)
 r=subprocess.run([sys.executable,str(Path(hooks.__file__)),'--clawd-desk','agy'],input=b'invalid',capture_output=True)
 assert r.stdout.strip()==b'{}'
 cli=Path(root)/'cli';cli.mkdir();(cli/'hooks.py').write_bytes(Path(hooks.__file__).read_bytes());(cli/'ClawdDesk.exe').write_bytes(b'')
 env=dict(os.environ,CODEX_HOME=str(cli/'codex'),CLAUDE_CONFIG_DIR=str(cli/'claude'),USERPROFILE=str(cli/'home'),HOME=str(cli/'home'),PYTHONIOENCODING='utf-8')
 for action in ('install','remove'):
  r=subprocess.run([sys.executable,str(cli/'hooks.py'),action,'all'],capture_output=True,env=env)
  assert r.returncode==0,r.stderr
  assert (json.loads((cli/'home'/'.gemini'/'config'/'hooks.json').read_text()) .get('clawddesk') is not None)==(action=='install')
  if action=='install':
   codex_hooks=json.loads((cli/'codex'/'hooks.json').read_text())['hooks']
   assert codex_hooks['Interrupt'][0]['hooks'][0]['timeout']==3
   assert codex_hooks['SessionEnd'][0]['hooks'][0]['timeout']==3
   cmd=codex_hooks['Stop'][0]['hooks'][0]['command']
   hook_script=cli/'hooks.py'
   original_script=hook_script.read_bytes()
   hook_script.write_text('import sys; sys.stdout.buffer.write(sys.stdin.buffer.read())')
   payload=json.dumps({'hook_event_name':'Stop','last_assistant_message':'完了'},ensure_ascii=False).encode()
   shell=['powershell.exe','-NoProfile','-Command'] if os.name=='nt' else ['sh','-c']
   try:
    result=subprocess.run([*shell,cmd],input=payload,capture_output=True,timeout=10)
    assert result.returncode==0 and result.stdout==payload,result
   finally:hook_script.write_bytes(original_script)
 os.environ['CODEX_HOME']=root
 os.environ['CLAUDE_CONFIG_DIR']=root
 for a in ['codex','claude']:
  p=hooks.config(a)
  orig={'hooks':{'Stop':[{'hooks':[{'type':'command','command':'echo keep'}]}]},'other':123}
  # 旧版の --clawd-desk-v2 登録（今は登録しないイベントにも残っている想定）
  legacy=lambda:{'type':'command','command':'python C:/old/hooks.py --clawd-desk-v2 '+a}
  seeded=json.loads(json.dumps(orig))
  seeded['hooks']['Stop'].append({'hooks':[legacy()]})
  seeded['hooks']['OldEvent']=[{'hooks':[legacy()]}]
  p.write_text(json.dumps(seeded))
  hooks.update(a,True);hooks.update(a,True)
  text=p.read_text();data=json.loads(text)
  assert len(data['hooks']['Stop'])==2 and 'OldEvent' not in data['hooks'] and '-v2' not in text,text
  assert set(data['hooks'])==set(hooks.events(a)),data['hooks'].keys()
  assert all(g['hooks'][0]['command'].endswith(' --clawd-desk '+a) for e in hooks.events(a) for g in data['hooks'][e][-1:])
  if a=='claude':assert data['hooks']['Notification'][0]['matcher']=='idle_prompt'
  else:assert 'Interrupt' in data['hooks']
  hooks.update(a,False);assert json.loads(p.read_text())==orig
 p=hooks.config('codex')
 seeded={'hooks':{'Stop':[{'hooks':[{'type':'command','command':'python old.py --clawd-desk codex'}]},
                          {'hooks':[{'type':'command','command':'echo keep'}]}]}}
 p.write_text(json.dumps(seeded))
 hooks.update('codex',True)
 stop=json.loads(p.read_text())['hooks']['Stop']
 assert stop[0]['hooks'][0]['command'].endswith(' --clawd-desk codex') and stop[1]==seeded['hooks']['Stop'][1]
 cases=[('codex','Stop','done'),('codex','StopFailure','error'),('claude','PostToolUseFailure','error'),('codex','PostToolUse','error'),('claude','PostToolUse','start'),
        ('codex','SessionEnd','end'),('codex','UserPromptSubmit','start'),('codex','Interrupt','end'),('claude','Notification','end')]
 for agent,name,target in cases:
  with patch('subprocess.run') as run,patch.object(hooks,'find_exe',return_value=Path('ClawdDesk.exe')),patch('json.load',return_value={'session_id':'private','hook_event_name':name,'tool_response':{'exit_code':3},'notification_type':'idle_prompt'}):
   hooks.relay(agent);args=run.call_args.args[0];assert args[2]==target and 'private' not in str(args),(agent,name,args)
 assert hooks.event({'hook_event_name':'PostToolUse','tool_response':{'exit_code':0}})=='start'
 assert hooks.event({'hook_event_name':'Notification','notification_type':'permission_prompt'},'claude') is None
 # exe が見つからなければ何もしない
 with patch('subprocess.run') as run,patch.object(hooks,'find_exe',return_value=None),patch('json.load',return_value={'hook_event_name':'Stop'}):
  hooks.relay('codex');assert not run.called
 # exe は同じフォルダー優先、なければ release\ を使う
 d=Path(root)/'repo';(d/'release').mkdir(parents=True);(d/'release'/'ClawdDesk.exe').write_bytes(b'')
 with patch.object(hooks,'script',d/'hooks.py'):
  assert hooks.find_exe()==d/'release'/'ClawdDesk.exe'
  (d/'ClawdDesk.exe').write_bytes(b'');assert hooks.find_exe()==d/'ClawdDesk.exe'
 # exe がない場所での install は理由と探した場所を示して中断（設定は変更しない）
 e=Path(root)/'empty';e.mkdir();(e/'hooks.py').write_bytes(Path(hooks.__file__).read_bytes())
 r=subprocess.run([sys.executable,'-B',str(e/'hooks.py'),'install','codex'],capture_output=True,env=dict(os.environ,CODEX_HOME=str(e),PYTHONIOENCODING='utf-8'))
 assert r.returncode==1 and str(e/'release'/'ClawdDesk.exe') in r.stderr.decode('utf-8') and not (e/'hooks.json').exists(),r
 # 中継は Ctrl+C を無視する（CLI終了時の連打で end が届かなくなるのを防ぐ）
 code="import hooks,signal,sys;hooks.shield();sys.exit(0 if signal.getsignal(signal.SIGINT)==signal.SIG_IGN else 1)"
 assert subprocess.run([sys.executable,'-c',code],cwd=str(Path(hooks.__file__).parent)).returncode==0
print('hooks OK')
