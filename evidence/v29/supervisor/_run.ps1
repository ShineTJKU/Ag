$env:HERMES_HOME = 'C:\Users\29170\AppData\Local\Hermes Agent CN Desktop\data\hermes-home'
$rt = 'C:\Users\29170\AppData\Local\Hermes Agent CN Desktop\data\versions\0.19.0-cn.7\hermes-agent-cn-runtime-win32-x64.exe'
& $rt @args
exit $LASTEXITCODE
