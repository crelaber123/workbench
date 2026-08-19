#Requires -Version 5.1
<#
.SYNOPSIS
  Workbench — Windows 卸载（保留 MySQL 数据）
#>
[CmdletBinding()]
param(
  [switch]$Force,
  [switch]$Help
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$Script:TotalSteps = 5
$Script:Step = 0
$Script:InstallPrefix = Join-Path $env:LOCALAPPDATA 'Workbench'
$Script:ConfigDir = Join-Path $env:USERPROFILE '.workbench'
$Script:TaskName = 'WorkbenchServer'

function Write-StepBegin([string]$Message) {
  $Script:Step++
  Write-Host ""
  Write-Host ("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━") -ForegroundColor Cyan
  Write-Host ("[步骤 {0}/{1}] {2}" -f $Script:Step, $Script:TotalSteps, $Message) -ForegroundColor Cyan
  Write-Host ("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━") -ForegroundColor Cyan
}

function Write-Ok([string]$Message) { Write-Host ("  ✔ {0}" -f $Message) -ForegroundColor Green }
function Write-Detail([string]$Message) { Write-Host ("  · {0}" -f $Message) -ForegroundColor Gray }
function Write-WarnLine([string]$Message) { Write-Host ("  ⚠ {0}" -f $Message) -ForegroundColor Yellow }
function Die([string]$Message) {
  Write-Host ("  ✘ {0}" -f $Message) -ForegroundColor Red
  exit 1
}

if ($Help) {
  @"
Workbench Windows 卸载脚本

用法:
  .\uninstall.ps1
  .\uninstall.ps1 -Force

默认保留 MySQL 数据与系统级 MySQL 软件包。
"@ | Write-Host
  exit 0
}

Write-Host ""
Write-Host "╔══════════════════════════════════════════════════╗" -ForegroundColor Magenta
Write-Host "║         Workbench 卸载程序 (Windows)             ║" -ForegroundColor Magenta
Write-Host "╚══════════════════════════════════════════════════╝" -ForegroundColor Magenta
Write-Detail "将移除: $($Script:InstallPrefix)"
Write-Detail "将移除: $($Script:ConfigDir)"
Write-Detail "将移除: 任务计划 $($Script:TaskName)"
Write-WarnLine "不会删除: MySQL 数据与系统级软件包"
Write-Host ""

Write-StepBegin "确认卸载操作"
if (-not $Force) {
  if (-not (Test-Path $Script:InstallPrefix)) {
    Write-WarnLine "未检测到安装目录 $($Script:InstallPrefix)"
    $ans = Read-Host "  是否仍继续清理残留配置？[y/N]"
    if ($ans -notmatch '^[yY]') {
      Write-Detail "已取消卸载"
      exit 0
    }
  } else {
    $ans = Read-Host "  确认卸载 Workbench？[y/N]"
    if ($ans -notmatch '^[yY]') {
      Write-Detail "用户取消，卸载已中止"
      exit 0
    }
  }
}
Write-Ok "用户已确认卸载"

Write-StepBegin "停止进程与任务"
try {
  Stop-ScheduledTask -TaskName $Script:TaskName -ErrorAction SilentlyContinue
} catch { }
Unregister-ScheduledTask -TaskName $Script:TaskName -Confirm:$false -ErrorAction SilentlyContinue
Write-Ok "已移除任务计划（若存在）"

Get-Process -Name 'workbench-shell', 'workbench-server' -ErrorAction SilentlyContinue | ForEach-Object {
  Write-Detail ("结束进程: {0} (PID {1})" -f $_.Name, $_.Id)
  Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
}
Write-Ok "相关进程已停止"

Write-StepBegin "删除安装目录"
if (Test-Path $Script:InstallPrefix) {
  Remove-Item -Recurse -Force $Script:InstallPrefix
  Write-Ok "已删除 $($Script:InstallPrefix)"
} else {
  Write-Detail "安装目录不存在，跳过"
}

Write-StepBegin "删除配置目录"
if (Test-Path $Script:ConfigDir) {
  Remove-Item -Recurse -Force $Script:ConfigDir
  Write-Ok "已删除 $($Script:ConfigDir)"
} else {
  Write-Detail "配置目录不存在，跳过"
}

Write-StepBegin "完成"
Write-Ok "卸载完成（MySQL 数据已保留）"
Write-Host ""
