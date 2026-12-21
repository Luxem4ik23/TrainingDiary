param([string]$PgBin = 'D:\PostgreSQL\18\bin')
$ErrorActionPreference='Stop'
$root=$PSScriptRoot
$state=Join-Path $env:LOCALAPPDATA 'MireaTrainingDiary'
$data=Join-Path $state 'postgres'
New-Item -ItemType Directory -Force $state | Out-Null
if (!(Test-Path (Join-Path $PgBin 'pg_ctl.exe'))) { throw 'Set -PgBin to the PostgreSQL bin directory' }
function Pg($cmdName,[string[]]$arguments) {
 & (Join-Path $PgBin "$cmdName.exe") @arguments
 if ($LASTEXITCODE) {throw "$cmdName failed"}
}
function RandomKey { $bytes=New-Object byte[] 32; $rng=[Security.Cryptography.RandomNumberGenerator]::Create();try{$rng.GetBytes($bytes)}finally{$rng.Dispose()};return [BitConverter]::ToString($bytes).Replace('-','') }
$settings=Join-Path $state 'config.json'
if (!(Test-Path $settings)) {@{password=(RandomKey);key=(RandomKey)} | ConvertTo-Json | Set-Content -Encoding ascii $settings}
$config=Get-Content $settings -Raw | ConvertFrom-Json
if (!(Test-Path (Join-Path $data 'PG_VERSION'))) {
 $pw=Join-Path $state 'init-password.tmp'
 try {Set-Content -Encoding ascii $pw $config.password;Pg 'initdb' @('-D',$data,'-U','diary','-A','scram-sha-256',"--pwfile=$pw",'--encoding=UTF8','--locale=C')}finally{Remove-Item -LiteralPath $pw -ErrorAction SilentlyContinue}
}
& (Join-Path $PgBin 'pg_ctl.exe') status -D $data | Out-Null
if($LASTEXITCODE){Pg 'pg_ctl' @('start','-D',$data,'-l',(Join-Path $state 'pg.log'),'-o','"-h 127.0.0.1 -p 55439"','-w')}
$env:PGPASSWORD=$config.password
foreach($file in (Get-ChildItem (Join-Path $root 'backend\migrations\*.sql') | Sort-Object Name)){Pg 'psql' @('-v','ON_ERROR_STOP=1','-h','127.0.0.1','-p','55439','-U','diary','-d','postgres','-f',$file.FullName)}
$env:DATABASE_URL="postgres://diary:$($config.password)@127.0.0.1:55439/postgres?sslmode=disable"
$env:JWT_SECRET=$config.key
$env:HTTP_ADDR='127.0.0.1:8080'
& (Join-Path $root 'output\training-api.exe')

