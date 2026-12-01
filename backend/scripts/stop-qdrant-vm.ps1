param(
    [switch]$WhatIf
)

$ErrorActionPreference = "Stop"

$install = (Get-ItemProperty 'HKLM:\SOFTWARE\WOW6432Node\VMware, Inc.\VMware Workstation' -ErrorAction SilentlyContinue).InstallPath
if (-not $install) {
    $install = (Get-ItemProperty 'HKLM:\SOFTWARE\VMware, Inc.\VMware Workstation' -ErrorAction SilentlyContinue).InstallPath
}
if (-not $install) { throw "未找到 VMware Workstation 安装路径" }
$vmrun = Join-Path $install "vmrun.exe"
if (-not (Test-Path $vmrun)) { throw "找不到 vmrun: $vmrun" }

$vmx = Get-ChildItem -Path "E:\VMware" -Filter *.vmx -Recurse -ErrorAction SilentlyContinue |
    Where-Object { $_.Name -like "Ubuntu*.vmx" } |
    Select-Object -First 1 -ExpandProperty FullName
if (-not $vmx) { throw "未找到 Ubuntu 虚拟机" }

$list = (& $vmrun -T ws list 2>$null | Out-String)
if ($list -notmatch 'Total running VMs:\s*[1-9]') {
    Write-Host "Ubuntu 虚拟机未运行"
    exit 0
}

if ($WhatIf) {
    Write-Host ("将关闭虚拟机: " + $vmx)
    exit 0
}

Write-Host "正在关闭 Ubuntu 虚拟机..."
& $vmrun -T ws stop $vmx soft | Out-Null
if ($LASTEXITCODE -ne 0) {
    throw "关闭虚拟机失败，vmrun 退出码: $LASTEXITCODE"
}
Write-Host "已发送关机命令"
