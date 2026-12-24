# Abre el instalador. Todo el codigo esta en Instalador.cs (se puede leer).
# Solo ASCII y compatible con Windows PowerShell 5.1.
param([switch]$SoloCargar)
$ErrorActionPreference = 'Stop'
try {
    $cs = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'Instalador.cs'), [Text.Encoding]::UTF8)
    Add-Type -TypeDefinition $cs -ReferencedAssemblies System.Windows.Forms, System.Drawing
    if (-not $SoloCargar) { [DLCastellano.Ventana]::Abrir($PSScriptRoot) }
}
catch {
    if ($SoloCargar) { throw }
    Write-Host $_.Exception.Message
    exit 1
}
