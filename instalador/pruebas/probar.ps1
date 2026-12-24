# Pruebas del instalador con un juego de mentira. No abre ventanas ni toca Vita3K.
# Uso: powershell -NoProfile -ExecutionPolicy Bypass -File probar.ps1
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot '..\archivos\instalador.ps1') -SoloCargar
$tilde = [string][char]0xF3
$raiz = Join-Path ([IO.Path]::GetTempPath()) ("dl prueba traducci" + $tilde + "n & (1) " + [guid]::NewGuid().ToString('N'))
$pk = Join-Path $raiz 'paquete'
[void][IO.Directory]::CreateDirectory($pk)
$script:mal = 0
function Assert-True($que, $ok) { if ($ok) { "  bien  $que" } else { "  MAL   $que"; $script:mal++ } }
function Get-Sha($b) { $h = [Security.Cryptography.SHA256]::Create(); [BitConverter]::ToString($h.ComputeHash([byte[]]$b)).Replace('-', '') }
function Get-Var([long]$n) { $r = New-Object Collections.Generic.List[byte]; $r.Add([byte]($n -band 127)); while (($n = $n -shr 7) -gt 0) { $r.Insert(0, [byte](($n -band 127) -bor 128)) }; , $r.ToArray() }

# Juego de mentira: 300.000 bytes. Resultado: copia, texto nuevo, relleno, copia y copia solapada.
$rnd = New-Object Random 7
$orig = New-Object byte[] 300000; $rnd.NextBytes($orig)
$nuevo = New-Object byte[] 50; $rnd.NextBytes($nuevo)
$m = New-Object IO.MemoryStream
$m.Write($orig, 0, 200000); $m.Write($nuevo, 0, 50); for ($i = 0; $i -lt 1000; $i++) { $m.WriteByte(65) }
$m.Write($orig, 250000, 50000); $ult = $orig[299999]; for ($i = 0; $i -lt 500; $i++) { $m.WriteByte($ult) }
$res = $m.ToArray()
$datos = [byte[]]($nuevo + [byte]65)
$inst = [byte[]](@(19) + (Get-Var 200000) + @(1) + (Get-Var 50) + @(0) + (Get-Var 1000) + @(19) + (Get-Var 50000) + @(35) + (Get-Var 500))
$dir = [byte[]]((Get-Var 0) + (Get-Var 250000) + (Get-Var 1))
$cuerpo = [byte[]]((Get-Var $res.Length) + @(0) + (Get-Var $datos.Length) + (Get-Var $inst.Length) + (Get-Var $dir.Length) + $datos + $inst + $dir)
$xd = [byte[]](@(0xD6, 0xC3, 0xC4, 0, 0, 1) + (Get-Var 300000) + (Get-Var 0) + (Get-Var $cuerpo.Length) + $cuerpo)
[IO.File]::WriteAllBytes((Join-Path $pk 'parche.xdelta'), $xd)
$vieja = New-Object byte[] 1234
$ini = "juego=Prueba`ntitle_id=PCSG00272`nversion=0`noriginal_bytes=300000`noriginal_sha256=$(Get-Sha $orig)`nresultado_bytes=$($res.Length)`nresultado_sha256=$(Get-Sha $res)`nxdelta_bytes=$($xd.Length)`nxdelta_sha256=$(Get-Sha $xd)`nanteriores=1234:$(Get-Sha $vieja)`n"
[IO.File]::WriteAllText((Join-Path $pk 'parche.ini'), $ini)
$P = [DLCastellano.Parche]::Leer($pk)

$script:n = 0
function New-Game($bytes) {
    $script:n++
    $d = Join-Path $raiz "vita$($script:n)\ux0\app\PCSG00272\data"
    [void][IO.Directory]::CreateDirectory($d)
    if ($bytes) { [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk'), $bytes) }
    $d
}
function New-Motor { $x = New-Object DLCastellano.Motor $P; $x.EmuladorAbierto = [Func[bool]] { $false }; $x }
function Get-Error($accion) { try { & $accion; '' } catch { $e = $_.Exception; while ($e.InnerException) { $e = $e.InnerException }; [DLCastellano.Ventana]::Explicar($e) } }
function Get-FileSha($d, $f) { $r = Join-Path $d $f; if ([IO.File]::Exists($r)) { Get-Sha ([IO.File]::ReadAllBytes($r)) } else { 'no' } }
function Get-Names($d) { ([IO.Directory]::GetFiles($d) | ForEach-Object { [IO.Path]::GetFileName($_) } | Sort-Object) -join ',' }
$O = Get-Sha $orig; $R = Get-Sha $res

try {
    'Instalar y volver'
    $d = New-Game $orig; $x = New-Motor; $x.Instalar($d)
    Assert-True 'queda el castellano y el original al lado' (((Get-FileSha $d 'GAME.cpk') -eq $R) -and ((Get-FileSha $d 'GAME.cpk.japones') -eq $O))
    $x.Instalar($d); Assert-True 'repetir no cambia nada' ((Get-Names $d) -eq 'GAME.cpk,GAME.cpk.japones')
    $x.Restaurar($d); Assert-True 'vuelve el japones, sin restos' (((Get-FileSha $d 'GAME.cpk') -eq $O) -and ((Get-Names $d) -eq 'GAME.cpk'))
    $x.Restaurar($d); Assert-True 'repetir la vuelta no cambia nada' ((Get-FileSha $d 'GAME.cpk') -eq $O)

    'Archivos que no son los esperados'
    $malo = [byte[]]$orig.Clone(); $malo[5] = $malo[5] -bxor 1; $d = New-Game $malo
    Assert-True 'mismo tamano, contenido distinto: se niega' ((Get-Error { (New-Motor).Instalar($d) }) -like '*no es el japon*')
    Assert-True 'y no toca nada' (((Get-FileSha $d 'GAME.cpk') -eq (Get-Sha $malo)) -and ((Get-Names $d) -eq 'GAME.cpk'))
    $otro = New-Object byte[] 777; $d = New-Game $otro
    Assert-True 'otro parche sin original: se niega' ((Get-Error { (New-Motor).Instalar($d) }) -like '*no es el japon*')
    [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk.japones'), $orig); (New-Motor).Instalar($d)
    Assert-True 'otro parche con original: instala y lo conserva' (((Get-FileSha $d 'GAME.cpk') -eq $R) -and ((Get-FileSha $d 'GAME.cpk.anterior') -eq (Get-Sha $otro)) -and ((Get-FileSha $d 'GAME.cpk.japones') -eq $O))
    $d = New-Game $otro; [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk.japones'), $malo)
    Assert-True 'original guardado danado: se niega a instalar' ((Get-Error { (New-Motor).Instalar($d) }) -like '*no es el japon*')
    Assert-True 'original guardado danado: se niega a volver' ((Get-Error { (New-Motor).Restaurar($d) }) -like '*guardado est*')
    $d = New-Game $vieja; [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk.japones'), $orig); (New-Motor).Instalar($d)
    Assert-True 'actualizar una version anterior nuestra, sin restos' (((Get-FileSha $d 'GAME.cpk') -eq $R) -and ((Get-Names $d) -eq 'GAME.cpk,GAME.cpk.japones'))

    foreach ($nom in 'GAME.cpk_bak', 'GAME - copia.cpk') {
        $d = New-Game $otro; [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk.japones'), $malo); [IO.File]::WriteAllBytes((Join-Path $d $nom), $orig); (New-Motor).Instalar($d)
        Assert-True "encuentra el original llamado [$nom] y aparta el danado" (((Get-FileSha $d 'GAME.cpk') -eq $R) -and ((Get-FileSha $d 'GAME.cpk.japones') -eq $O) -and ((Get-FileSha $d 'GAME.cpk.japones.otro') -eq (Get-Sha $malo)))
        (New-Motor).Restaurar($d); Assert-True '  y vuelve al japones' ((Get-FileSha $d 'GAME.cpk') -eq $O)
    }
    $d = New-Game $null; [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk_bak'), $orig); (New-Motor).Instalar($d)
    Assert-True 'sin GAME.cpk pero con el original al lado: instala' (((Get-FileSha $d 'GAME.cpk') -eq $R) -and ((Get-Names $d) -eq 'GAME.cpk,GAME.cpk.japones'))
    $fuera = Join-Path $raiz 'mi copia.cpk'; [IO.File]::WriteAllBytes($fuera, $orig)
    $d = New-Game $otro; $x = New-Motor; $x.Elegido = $fuera; $x.Instalar($d)
    Assert-True 'original elegido en otra carpeta: instala y no lo mueve' (((Get-FileSha $d 'GAME.cpk') -eq $R) -and ((Get-FileSha $d 'GAME.cpk.japones') -eq $O) -and [IO.File]::Exists($fuera) -and ((Get-FileSha $d 'GAME.cpk.anterior') -eq (Get-Sha $otro)))
    [IO.File]::WriteAllBytes($fuera, $malo); $d = New-Game $otro; $x = New-Motor; $x.Elegido = $fuera
    Assert-True 'elegido que no es el original: se niega' ((Get-Error { $x.Instalar($d) }) -like '*has elegido no es*')
    Assert-True 'y no toca nada' ((Get-Names $d) -eq 'GAME.cpk')
    $d = New-Game $orig; [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk.japones.parcial'), $otro); (New-Motor).Instalar($d)
    Assert-True 'corte copiando el original: limpia el resto' ((Get-Names $d) -eq 'GAME.cpk,GAME.cpk.japones')

    'Parche danado'
    $px = Join-Path $pk 'parche.xdelta'; $roto = [byte[]]$xd.Clone(); $roto[60] = $roto[60] -bxor 255; [IO.File]::WriteAllBytes($px, $roto)
    $d = New-Game $orig
    Assert-True 'se detecta antes de empezar' ((Get-Error { (New-Motor).Instalar($d) }) -like '*parche no est*')
    $P.ShaXdelta = Get-Sha $roto
    Assert-True 'y aunque colara, se descarta el resultado' ((Get-Error { (New-Motor).Instalar($d) }) -ne '')
    Assert-True 'el juego sigue igual y sin restos' (((Get-FileSha $d 'GAME.cpk') -eq $O) -and ((Get-Names $d) -eq 'GAME.cpk'))
    $P.ShaXdelta = Get-Sha $xd; [IO.File]::WriteAllBytes($px, $xd)

    'Cortes, bloqueos y espacio'
    $d = New-Game $null; [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk.japones'), $orig); [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk.parcial'), $otro)
    (New-Motor).Instalar($d); Assert-True 'corte entre los dos cambios de nombre: se recupera e instala' (((Get-FileSha $d 'GAME.cpk') -eq $R) -and ((Get-Names $d) -eq 'GAME.cpk,GAME.cpk.japones'))
    $d = New-Game $orig; [IO.File]::WriteAllBytes((Join-Path $d 'GAME.cpk.parcial'), $otro); (New-Motor).Restaurar($d)
    Assert-True 'corte mientras creaba el archivo: limpia el resto' ((Get-Names $d) -eq 'GAME.cpk')
    $d = New-Game $orig; $s = [IO.File]::Open((Join-Path $d 'GAME.cpk'), 'Open', 'Read', 'ReadWrite')
    Assert-True 'archivo en uso: lo explica' ((Get-Error { (New-Motor).Instalar($d) }) -like '*Otro programa*'); $s.Close()
    $x = New-Motor; $x.EmuladorAbierto = [Func[bool]] { $true }
    Assert-True 'Vita3K abierto: lo explica' ((Get-Error { $x.Instalar($d) }) -like '*Vita3K est*')
    $x = New-Motor; $x.EspacioLibre = [Func[string, long]] { param($q) 1000 }
    Assert-True 'sin espacio: lo explica' ((Get-Error { $x.Instalar($d) }) -like '*Falta espacio*')
    $x = New-Motor; $x.Cancelado = $true; [void](Get-Error { $x.Instalar($d) })
    Assert-True 'cancelar no deja restos' (((Get-FileSha $d 'GAME.cpk') -eq $O) -and ((Get-Names $d) -eq 'GAME.cpk'))
    [IO.File]::SetAttributes((Join-Path $d 'GAME.cpk'), 'ReadOnly'); $x = New-Motor; $x.Instalar($d); $x.Restaurar($d)
    Assert-True 'archivo de solo lectura: funciona' ((Get-FileSha $d 'GAME.cpk') -eq $O)

    'Encontrar el juego'
    $v = Join-Path $raiz "vita$($script:n)"; $B = [DLCastellano.Buscador]
    foreach ($c in '', 'ux0', 'ux0\app', 'ux0\app\PCSG00272', 'ux0\app\PCSG00272\data') { Assert-True "desde [$c]" ($B::DesdeCarpeta((Join-Path $v $c), 'PCSG00272') -eq $d) }
    $e = Join-Path $raiz 'emu'; [void][IO.Directory]::CreateDirectory($e)
    [IO.File]::WriteAllText((Join-Path $e 'config.yml'), "a: 1`npref-path: $v\`n"); Assert-True 'desde config.yml (pref-path)' ($B::DesdeCarpeta($e, 'PCSG00272') -eq $d)
    [IO.File]::WriteAllText((Join-Path $e 'config.yml'), "pref-path: `"$($v.Replace('\','\\'))`"`n"); Assert-True 'pref-path entre comillas' ($B::DesdeCarpeta($e, 'PCSG00272') -eq $d)
    Assert-True 'carpeta sin juego: nada' ($null -eq $B::DesdeCarpeta($pk, 'PCSG00272'))

    $o2 = Join-Path $raiz 'otra\ux0\app\PCSG00826\data'; [void][IO.Directory]::CreateDirectory($o2); [IO.File]::WriteAllBytes((Join-Path $o2 'STORY.cpk'), $otro)
    Assert-True 'otro juego de la saga: lo reconoce' ($B::OtroJuego((Join-Path $raiz 'otra'), 'PCSG00272') -like 'LUNATIC*')
    Assert-True 'y no lo confunde con el nuestro' (($null -eq $B::DesdeCarpeta((Join-Path $raiz 'otra'), 'PCSG00272')) -and ($null -eq $B::OtroJuego($v, 'PCSG00272')))

    'Informe'
    $l = [DLCastellano.Ventana]::Limpiar("Error en 'C:\Users\Ana Ruiz\Vita3K\GAME.cpk' y D:\Mis cosas\x.cs:line 3")
    Assert-True 'no salen carpetas ni nombres' (($l -notlike '*Ana*') -and ($l -notlike '*Mis cosas*') -and ($l -like '*GAME.cpk*'))
}
finally {
    [IO.Directory]::GetFiles($raiz, '*', 'AllDirectories') | ForEach-Object { [IO.File]::SetAttributes($_, 'Normal') }
    [IO.Directory]::Delete($raiz, $true)
}
''
if ($script:mal) { "$($script:mal) pruebas MAL"; exit 1 } else { 'Todo bien' }
