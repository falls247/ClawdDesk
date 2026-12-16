import tempfile,os,json,sys,subprocess,shlex
from pathlib import Path
from unittest.mock import patch
import hooks
with tempfile.TemporaryDirectory(prefix='desk test ') as root:
 os.environ['CODEX_HOME']=root
 os.environ['CLAUDE_CONFIG_DIR']=root
 for a in ['codex','claude']:
  p=hooks.config(a)
  orig={'hooks':{'Stop':[{'hooks':[{'type':'command','command':'echo keep'}]}]},'other':123}
  p.write_text(json.dumps(orig))
  hooks.update(a,True);hooks.update(a,True)
  data=json.loads(p.read_text());assert len(data['hooks']['Stop'])==2
  hooks.update(a,False);assert json.loads(p.read_text())==orig
 for name,target in [('Stop','done'),('StopFailure','error'),('PostToolUseFailure','error'),('PostToolUse','error'),('SessionEnd','end'),('UserPromptSubmit','start')]:
  with patch('subprocess.run') as run,patch('json.load',return_value={'session_id':'private','hook_event_name':name,'tool_response':{'exit_code':3}}):
   hooks.relay('codex');args=run.call_args.args[0];assert args[2]==target and 'private' not in str(args)
print('hooks OK')
