param(
    [switch]$Gui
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
    Write-Host "正在启动 Ubuntu 虚拟机..."
    if ($Gui) {
        & $vmrun -T ws start $vmx gui | Out-Null
    } else {
        & $vmrun -T ws start $vmx nogui | Out-Null
    }
    Start-Sleep -Seconds 8
} else {
    Write-Host "Ubuntu 虚拟机已在运行"
}

Write-Host "正在获取虚拟机 IP..."
$ip = ""
for ($i = 0; $i -lt 30 -and -not $ip; $i++) {
    $out = (& $vmrun -T ws getGuestIPAddress $vmx 2>$null | Out-String).Trim()
    $parsed = $null
    if ([System.Net.IPAddress]::TryParse($out, [ref]$parsed)) {
        $ip = $out
    } else {
        Start-Sleep -Seconds 2
    }
}
if (-not $ip) {
    $ip = "192.168.247.128"
    Write-Host "未自动获取到 IP，使用默认值: $ip"
}

$url = "http://${ip}:6333"
Write-Host "Qdrant 地址: $url"

$ready = $false
for ($i = 0; $i -lt 30; $i++) {
    try {
        $resp = Invoke-RestMethod -Uri "$url/collections" -TimeoutSec 3
        if ($resp.status -eq "ok") {
            $ready = $true
            break
        }
    } catch {
        Start-Sleep -Seconds 2
    }
}

if (-not $ready) {
    throw "Qdrant 未就绪，请在虚拟机中执行: docker ps && docker logs qdrant"
}

Write-Host "Qdrant 已就绪"
Write-Host "请在 backend/configs/config.local.yaml 中确认:"
Write-Host "  qdrant.enabled: true"
Write-Host ("  qdrant.base_url: " + $url)
exit 0
