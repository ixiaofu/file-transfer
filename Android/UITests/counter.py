"""Run with FileTransfer on the home screen of an isolated Android emulator."""
import os
import subprocess as s, xml.etree.ElementTree as et, re,time,sys
def adb(*args): return s.check_output(['adb','-s',os.environ['ANDROID_SERIAL'],*args])
def nodes():
 time.sleep(.5)
 adb('shell','uiautomator','dump','/sdcard/ft39.xml')
 return list(et.fromstring(adb('exec-out','cat','/sdcard/ft39.xml')).iter('node'))
def press(n):
 a,b,c,d=map(int,re.findall(r'\d+',n.get('bounds')))
 adb('shell','input','tap',str((a+c)//2),str((b+d)//2))
def check():
 data=nodes()
 count=next(n for n in data if n.get("text","").startswith("并发文件"))
 assert count.get('clickable')=='false' and count.get('long-clickable')=='false'
 assert re.fullmatch(r'并发文件\s+\d+ / 10',count.get('text'))
 print(os.environ['ANDROID_SERIAL'],count.get('text'),count.get('class'),'clickable=false')
 return count
press(check())
check()
hist=next(n for n in nodes() if n.get('content-desc')=='历史记录')
press(hist)
assert any(n.get('text')=='历史记录' for n in nodes())
print('PASS count stays on home, history icon opens history')
adb('shell','input','keyevent','4')
