"""Drive the installed QA emulator, capturing actual Android screens."""
from pathlib import Path
import tempfile,json,subprocess,re,time,xml.etree.ElementTree as ET
out=Path(__file__).resolve().parents[1]/'docs/evidence'
out.mkdir(parents=True,exist_ok=True)
adb=str(Path.home()/'AppData/Local/Android/Sdk/platform-tools/adb.exe')
def run(*a):return subprocess.check_output([adb,'-s','emulator-5584',*a])
def shell(*a):return run('shell',*a)
def tree():
 shell('uiautomator','dump','/sdcard/diary-tree.xml')
 return ET.fromstring(shell('cat','/sdcard/diary-tree.xml'))
def tap(label):
 for attempt in range(3):
  nodes=tree().iter('node')
  for n in nodes:
   if label in [n.get('text'),n.get('resource-id')]:
    x,y,r,b=map(int,re.findall(r'\d+',n.get('bounds')))
    if b>y and r>x:shell('input','tap',str((x+r)//2),str((y+b)//2));return
  time.sleep(.5)
 raise Exception('Control missing: '+label)
def snap(name):
 time.sleep(.5);(out/(name+'.png')).write_bytes(run('exec-out','screencap','-p'))
def visible(label):
 return any(label in (n.get('text') or '') for n in tree().iter('node'))
login=json.loads((Path(tempfile.gettempdir())/'mirea-demo-login.json').read_text())
tap('Аккаунт')
tap('email');shell('input','text',login['email']);shell('input','keyevent','4')
tap('password');shell('input','text',login['password']);shell('input','keyevent','4')
tap('Войти');time.sleep(1);assert visible('Вход выполнен');snap('login')
tap('Восстановить');tap('OK');time.sleep(1);assert visible('Тренировок: 3')
snap('journal');tap('Прогресс');assert visible('35');snap('progress')
tap('Журнал');tap('Изменить');snap('editor')
tap('Сохранить');assert visible('Тренировок: 3')
shell('am','force-stop','ru.mirea.trainingdiary');shell('am','start','-W','-n','ru.mirea.trainingdiary/.DiaryActivity')
assert any(visible('Тренировок: 3') for _ in range(8))
tap('Удалить');tap('OK');assert visible('Тренировок: 2')
(out/'android-results.txt').write_text('Login, restore, graph, edit/save, process restart, deletion passed.',encoding='utf-8')

