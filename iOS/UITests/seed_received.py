"""Prepare a newly created, disposable iOS simulator before testReceivedFolder."""
import json, sys
from pathlib import Path
base = Path(sys.argv[1])
assert "CoreSimulator" in base.parts and "Application" in base.parts
state = base / "Library/Application Support/FileTransfer/state.json"
state.parent.mkdir(parents=True, exist_ok=True)
downloads = base / "Documents/Downloads"
folder = downloads / "旅行 #1 (2)"
folder.mkdir(parents=True)
(folder / "sample.txt").write_text("Received file")
items = [dict(Path="旅行",Local=folder.name,Dir=True,Done=True),
         dict(Path="旅行/sample.txt",Local=folder.name+"/sample.txt",Dir=False,Done=True,Size=13,Offset=13)]
with state.open("x") as stream:
    json.dump(dict(Container=str(base),Tasks=[dict(ID="folder-test",Title="ReceivedFolder",State="传输完成",
        Name="QA Mac",Folder=str(downloads),Items=items,Total=13,Bytes=13,
        Created="2026-12-01T12:00:00Z",Finished="2026-12-01T12:00:01Z")]),stream)
