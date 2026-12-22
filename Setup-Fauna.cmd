@echo off
setlocal
cd /d "%~dp0" || exit /b 1
echo Termolume 0.13 - BAMBI - Windows x64
echo Download: Python packages from PyPI, NavidGh/BambiMot from Hugging Face.
echo https://huggingface.co/NavidGh/BambiMot - CC BY-NC 4.0 - non-commercial use only.
echo Installa solo se consideri attendibile il modello PyTorch di questo autore.
pause
echo Modello e dipendenze restano nella cartella estratta.
if exist "ai\fauna\Scripts\python.exe" goto install
py -3.12 -I -c "import platform,struct; assert platform.machine().upper() in ('AMD64','X86_64') and struct.calcsize('P')==8" >nul 2>nul
if errorlevel 1 goto pythonpath
py -3.12 -I -m venv ai\fauna || goto fail
goto install
:pythonpath
python -I -c "import sys,struct; assert sys.version_info[:2]==(3,12) and struct.calcsize('P')==8" >nul 2>nul
if errorlevel 1 goto needpython
python -I -m venv ai\fauna || goto fail
:install
"ai\fauna\Scripts\python.exe" -I -m pip install --only-binary=:all: -r ai\fauna.lock || goto fail
"ai\fauna\Scripts\python.exe" -I ai\setup_fauna.py || goto fail
echo Fauna OK. Avvia Termolume.exe e apri AI. / Open Termolume.exe and select AI.
pause
exit /b 0
:needpython
echo Serve Python 3.12 x64. / Python 3.12 x64 required.
echo winget install --id Python.Python.3.12 -e --architecture x64
echo Riapri Setup-Fauna.cmd dopo l'installazione. / Run this setup again after installation.
pause
exit /b 1
:fail
echo Errore AI. Copia il messaggio qui sopra. / AI setup failed. Copy the error above.
pause
exit /b 1
