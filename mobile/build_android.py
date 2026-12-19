"""Build the Android APK using the local Android SDK and JDK."""
import os, subprocess, zipfile, shutil
from pathlib import Path
base=Path(__file__).resolve().parent
sdk=Path(os.environ.get("ANDROID_HOME",Path.home()/"AppData/Local/Android/Sdk"))
jdk=Path(os.environ.get("JAVA_HOME","D:/AndroidStudio/jbr"))
if not (jdk/"bin/javac.exe").exists(): jdk=Path("D:/AndroidStudio/jbr")
os.environ["JAVA_HOME"]=str(jdk)
os.environ["PATH"]=str(jdk/"bin")+os.pathsep+os.environ["PATH"]
tools=sorted((sdk/"build-tools").glob("*/aapt.exe"))[-1].parent
android=sorted((sdk/"platforms").glob("*/android.jar"))[-1]
work=base/"build"
work.mkdir(exist_ok=True)
classes=work/"classes"
classes.mkdir(exist_ok=True)
def run(*args):subprocess.run(list(map(str,args)),check=True,cwd=work)
run(jdk/"bin/javac.exe","-encoding","UTF-8","-source","8","-target","8","-classpath",android,"-d",classes,base/"src/DiaryActivity.java")
run(jdk/"bin/jar.exe","cf",work/"client.jar","-C",classes,".")
run(tools/"d8.bat","--min-api","26","--lib",android,"--output",work,work/"client.jar")
run(tools/"aapt.exe","package","-f","-M",base/"AndroidManifest.xml","-A",base/"assets","-I",android,"-F",work/"unsigned.apk")
with zipfile.ZipFile(work/"unsigned.apk","a") as apk: apk.write(work/"classes.dex","classes.dex")
run(tools/"zipalign.exe","-f","4",work/"unsigned.apk",work/"aligned.apk")
key=work/"debug.jks"
if not key.exists():run(jdk/"bin/keytool.exe","-genkeypair","-alias","demo","-keyalg","RSA","-keysize","2048","-validity","3650","-keystore",key,"-storepass","android","-keypass","android","-dname","CN=Training Diary Demo")
out=base.parent/"output/TrainingDiary.apk"
out.parent.mkdir(exist_ok=True)
run(tools/"apksigner.bat","sign","--ks",key,"--ks-pass","pass:android","--out",out,work/"aligned.apk")
run(tools/"apksigner.bat","verify",out)
print(out)

