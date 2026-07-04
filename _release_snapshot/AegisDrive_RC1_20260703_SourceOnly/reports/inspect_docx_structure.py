from docx import Document
from pathlib import Path
import sys


path = Path(sys.argv[1])
doc = Document(path)
print("FILE", path)
print("PARAS", len(doc.paragraphs))
for i, para in enumerate(doc.paragraphs[:200]):
    text = para.text.strip()
    if text:
        print(f"{i:03d}|{para.style.name}|{text}")
