"""Exercise the API on a running local instance. Only creates a new QA account."""
import json,uuid,secrets,urllib.request,urllib.error,os
from pathlib import Path
out=Path(__file__).resolve().parents[1]/'docs/evidence'
out.mkdir(parents=True,exist_ok=True)
email='practice-'+uuid.uuid4().hex[:8]+'@example.org'
password=secrets.token_urlsafe(18)
records=[]
def call(method,path,body=None,token='',expected=200):
 req=urllib.request.Request('http://127.0.0.1:'+os.getenv('API_PORT','8080')+path,method=method,data=json.dumps(body).encode() if body is not None else None,headers={'Content-Type':'application/json','Authorization':'Bearer '+token})
 try:r=urllib.request.urlopen(req,timeout=10)
 except urllib.error.HTTPError as e:r=e
 with r:
  data=r.read()
  if r.status!=expected:raise AssertionError((method,path,r.status))
  records.append([method,path,r.status])
 return json.loads(data) if data else None
assert call('GET','/health')['status']=='ok'
credentials={'email':email,'password':password}
call('POST','/auth/register',credentials)
t=call('POST','/auth/login',credentials)['accessToken']
assert call('GET','/me',token=t)['email']==email
call('GET','/workouts',expected=401)
e=call('POST','/exercises',{'name':'Squat','muscleGroup':'legs'},t,201)
w={'startedAt':'2026-12-19T12:00:00Z','durationMinutes':35,'notes':'Test','exercises':[{'exerciseId':e['id'],'position':1,'sets':[{'repetitions':8,'weightKg':42.5}]}]}
work=call('POST','/workouts',w,t,201); path='/workouts/'+work['id']
assert call('GET',path,token=t)['exercises'][0]['sets'][0]['weightKg']==42.5
w['notes']='Changed';assert call('PUT',path,w,t)['notes']=='Changed'
call('DELETE',path,token=t,expected=204);call('GET',path,token=t,expected=404)
assert call('GET','/diary',token=t)['revision']==0
demo=[{'id':str(uuid.uuid4()),'date':'2026-12-'+str(day),'duration':40,'note':'Силовая тренировка','exercises':[{'name':'Жим лёжа','sets':[{'reps':10,'kg':weight},{'reps':8,'kg':weight}]}]} for day,weight in [(10,30),(14,32.5),(19,35)]]
data={'revision':0,'entries':demo}
assert call('PUT','/diary',data,t)['revision']==1
call('PUT','/diary',data,t,409)
assert call('GET','/diary',token=t)['entries']==demo
(out/'api-results.json').write_text(json.dumps(records,indent=2),encoding='utf-8')
# Pass ephemeral credentials to emulator check via a temporary file only.
import tempfile
(Path(tempfile.gettempdir())/'mirea-demo-login.json').write_text(json.dumps(credentials))
print(len(records),'HTTP checks passed')

