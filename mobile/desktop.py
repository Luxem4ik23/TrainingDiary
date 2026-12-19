"""Local desktop edition of the Android diary. Run with Python 3."""
import argparse, json, sqlite3, urllib.request, urllib.error, webbrowser
from pathlib import Path
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
base=Path(__file__).resolve().parent
p=argparse.ArgumentParser()
p.add_argument('--port',type=int,default=8750)
p.add_argument('--db',type=Path,default=Path.home()/'training-diary.sqlite')
p.add_argument('--no-browser',action='store_true')
args=p.parse_args()
with sqlite3.connect(args.db) as db: db.execute("CREATE TABLE IF NOT EXISTS journal(id INTEGER PRIMARY KEY CHECK(id=1), body TEXT NOT NULL)")
class Handler(BaseHTTPRequestHandler):
 def send(self,status,data,mime='application/json'):
  self.send_response(status);self.send_header('Content-Type',mime);self.send_header('Content-Length',str(len(data)));self.end_headers();self.wfile.write(data)
 def handle_request(self):
  if self.headers.get('Host') not in {f'127.0.0.1:{args.port}',f'localhost:{args.port}'}:return self.send(403,b'{}')
  if self.command!='GET' and self.headers.get('Content-Type')!='application/json':return self.send(415,b'{}')
  n=int(self.headers.get('Content-Length',0))
  if not 0<=n<=1048576:return self.send(413,b'{}')
  body=self.rfile.read(n)
  if self.path=='/local':
   with sqlite3.connect(args.db) as db:
    if self.command=='PUT':
     try:
      obj=json.loads(body)
      if not isinstance(obj['entries'],list):raise ValueError()
     except (ValueError,TypeError,KeyError):return self.send(400,b'{}')
     db.execute("INSERT OR REPLACE INTO journal VALUES(1,?)",(body.decode(),));db.commit()
    row=db.execute("SELECT body FROM journal WHERE id=1").fetchone()
   return self.send(200,row[0].encode() if row else b'{"entries":[]}')
  if self.path in {'/api/auth/login','/api/auth/register','/api/diary'}:
   req=urllib.request.Request('http://127.0.0.1:8080'+self.path[4:],data=body or None,method=self.command,headers={'Content-Type':'application/json','Authorization':self.headers.get('Authorization','')})
   try:
    with urllib.request.urlopen(req,timeout=10) as res:return self.send(res.status,res.read())
   except urllib.error.HTTPError as e:return self.send(e.code,e.read())
   except OSError:return self.send(503,b'{}')
  files={'/':('index.html','text/html; charset=utf-8'),'/app.js':('app.js','application/javascript'),'/style.css':('style.css','text/css')}
  if self.path not in files:return self.send(404,b'{}')
  file,mime=files[self.path];self.send(200,(base/'assets'/file).read_bytes(),mime)
 do_GET=do_POST=do_PUT=handle_request
server=ThreadingHTTPServer(('127.0.0.1',args.port),Handler)
if not args.no_browser:webbrowser.open(f'http://127.0.0.1:{args.port}')
server.serve_forever()

