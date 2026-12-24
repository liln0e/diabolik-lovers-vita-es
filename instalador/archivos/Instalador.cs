// Instalador del parche en castellano para Vita3K (Windows).
// Sin programas externos: lee el parche xdelta (VCDIFF, RFC 3284), crea el
// GAME.cpk en castellano y guarda el japones al lado. C# 5 (PowerShell 5.1).
using System;
using System.Collections.Generic;
using System.ComponentModel;
using System.Diagnostics;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text;
using System.Threading;
using System.Windows.Forms;

namespace DLCastellano
{
    // Error con un texto pensado para quien usa el instalador.
    public class Aviso : Exception { public Aviso(string m) : base(m) { } }

    public enum Estado { NoEncontrado, Japones, Castellano, CastellanoAnterior, Desconocido }

    public delegate void Progreso(string paso, int porcentaje);

    // ---------------------------------------------------------------- parche.ini
    public class Parche
    {
        public string Juego, TitleId, Version, Ruta;
        public long TamOriginal, TamResultado, TamXdelta;
        public string ShaOriginal, ShaResultado, ShaXdelta;
        // Versiones publicadas antes: "tamano:sha256", separadas por comas.
        public Dictionary<string, long> Anteriores = new Dictionary<string, long>();

        public static Parche Leer(string carpeta)
        {
            var d = new Dictionary<string, string>();
            foreach (string l in File.ReadAllLines(Path.Combine(carpeta, "parche.ini"), Encoding.UTF8))
            {
                int i = l.IndexOf('=');
                if (l.StartsWith("#") || i < 1) continue;
                d[l.Substring(0, i).Trim()] = l.Substring(i + 1).Trim();
            }
            var p = new Parche();
            p.Juego = d["juego"]; p.TitleId = d["title_id"]; p.Version = d["version"];
            p.TamOriginal = long.Parse(d["original_bytes"]); p.ShaOriginal = d["original_sha256"].ToUpperInvariant();
            p.TamResultado = long.Parse(d["resultado_bytes"]); p.ShaResultado = d["resultado_sha256"].ToUpperInvariant();
            p.TamXdelta = long.Parse(d["xdelta_bytes"]); p.ShaXdelta = d["xdelta_sha256"].ToUpperInvariant();
            string a;
            if (d.TryGetValue("anteriores", out a))
                foreach (string x in a.Split(new[] { ',' }, StringSplitOptions.RemoveEmptyEntries))
                {
                    string[] q = x.Trim().Split(':');
                    p.Anteriores[q[1].ToUpperInvariant()] = long.Parse(q[0]);
                }
            p.Ruta = Path.Combine(carpeta, "parche.xdelta");
            return p;
        }
    }

    // -------------------------------------------------- lector de xdelta (VCDIFF)
    public static class Vcdiff
    {
        static readonly byte[] T1 = new byte[256], S1 = new byte[256], M1 = new byte[256];
        static readonly byte[] T2 = new byte[256], S2 = new byte[256], M2 = new byte[256];
        const byte NOOP = 0, ADD = 1, RUN = 2, COPY = 3;

        // Tabla de instrucciones por defecto del RFC 3284, apartado 5.6.
        static Vcdiff()
        {
            int i = 0;
            Pon(i++, RUN, 0, 0, NOOP, 0, 0);
            for (int s = 0; s <= 17; s++) Pon(i++, ADD, s, 0, NOOP, 0, 0);
            for (int m = 0; m <= 8; m++)
            {
                Pon(i++, COPY, 0, m, NOOP, 0, 0);
                for (int s = 4; s <= 18; s++) Pon(i++, COPY, s, m, NOOP, 0, 0);
            }
            for (int m = 0; m <= 5; m++)
                for (int a = 1; a <= 4; a++)
                    for (int c = 4; c <= 6; c++) Pon(i++, ADD, a, 0, COPY, c, m);
            for (int m = 6; m <= 8; m++)
                for (int a = 1; a <= 4; a++) Pon(i++, ADD, a, 0, COPY, 4, m);
            for (int m = 0; m <= 8; m++) Pon(i++, COPY, 4, m, ADD, 1, 0);
        }

        static void Pon(int i, byte t1, int s1, int m1, byte t2, int s2, int m2)
        {
            T1[i] = t1; S1[i] = (byte)s1; M1[i] = (byte)m1;
            T2[i] = t2; S2[i] = (byte)s2; M2[i] = (byte)m2;
        }

        static Exception Roto() { return new Aviso("El archivo del parche está dañado. Vuelve a descargar el instalador."); }

        static int Byte(Stream s) { int b = s.ReadByte(); if (b < 0) throw Roto(); return b; }

        static long Num(Stream s)
        {
            long v = 0;
            for (int i = 0; i < 9; i++)
            {
                int b = Byte(s);
                v = (v << 7) + (b & 127);
                if ((b & 128) == 0) return v;
            }
            throw Roto();
        }

        static long Num(byte[] d, ref int p, int fin)
        {
            long v = 0;
            for (int i = 0; i < 9; i++)
            {
                if (p >= fin) throw Roto();
                int b = d[p++];
                v = (v << 7) + (b & 127);
                if ((b & 128) == 0) return v;
            }
            throw Roto();
        }

        static void Lee(Stream s, byte[] b, int off, int n)
        {
            while (n > 0) { int k = s.Read(b, off, n); if (k <= 0) throw Roto(); off += k; n -= k; }
        }

        static uint Adler(byte[] d, int n)
        {
            uint a = 1, b = 0; int i = 0;
            while (n > 0)
            {
                int k = Math.Min(n, 5552); n -= k;
                while (k-- > 0) { a += d[i++]; b += a; }
                a %= 65521; b %= 65521;
            }
            return (b << 16) | a;
        }

        public static void Aplicar(Stream original, Stream parche, Action<byte[], int> salida)
        {
            if (Byte(parche) != 0xD6 || Byte(parche) != 0xC3 || Byte(parche) != 0xC4 || Byte(parche) != 0) throw Roto();
            int cab = Byte(parche);
            if ((cab & 3) != 0) throw Roto();            // sin compresión secundaria ni tabla propia
            if ((cab & 4) != 0) parche.Seek(Num(parche), SeekOrigin.Current);

            byte[] dst = new byte[0], sec = new byte[0];
            var cerca = new long[4]; var igual = new long[3 * 256];
            int w;
            while ((w = parche.ReadByte()) >= 0)
            {
                if ((w & 2) != 0) throw Roto();
                long srcTam = 0, srcPos = 0;
                if ((w & 1) != 0) { srcTam = Num(parche); srcPos = Num(parche); }
                Num(parche);
                long tam = Num(parche);
                if (tam > (1 << 28) || Byte(parche) != 0) throw Roto();
                long nd = Num(parche), ni = Num(parche), na = Num(parche);
                if (nd + ni + na > (1 << 29) || srcPos + srcTam > original.Length) throw Roto();
                uint suma = 0;
                if ((w & 4) != 0) for (int k = 0; k < 4; k++) suma = (suma << 8) | (uint)Byte(parche);
                int total = (int)(nd + ni + na);
                if (sec.Length < total) sec = new byte[total];
                if (dst.Length < tam) dst = new byte[(int)tam];
                Lee(parche, sec, 0, total);

                int pd = 0, fd = (int)nd, pi = fd, fi = fd + (int)ni, pa = fi, fa = total, t = 0;
                Array.Clear(cerca, 0, 4); Array.Clear(igual, 0, igual.Length);
                int sig = 0;
                while (pi < fi)
                {
                    int op = sec[pi++];
                    for (int parte = 0; parte < 2; parte++)
                    {
                        byte tipo = parte == 0 ? T1[op] : T2[op];
                        if (tipo == NOOP) continue;
                        long n = parte == 0 ? S1[op] : S2[op];
                        int modo = parte == 0 ? M1[op] : M2[op];
                        if (n == 0) n = Num(sec, ref pi, fi);
                        if (n > tam - t) throw Roto();
                        int z = (int)n;
                        if (tipo == ADD)
                        {
                            if (z > fd - pd) throw Roto();
                            Buffer.BlockCopy(sec, pd, dst, t, z); pd += z; t += z;
                        }
                        else if (tipo == RUN)
                        {
                            if (pd >= fd) throw Roto();
                            byte v = sec[pd++];
                            for (int k = 0; k < z; k++) dst[t++] = v;
                        }
                        else
                        {
                            long aqui = srcTam + t, dir;
                            if (modo < 6)
                            {
                                dir = Num(sec, ref pa, fa);
                                if (modo == 1) dir = aqui - dir;
                                else if (modo > 1) dir += cerca[modo - 2];
                            }
                            else
                            {
                                if (pa >= fa) throw Roto();
                                dir = igual[(modo - 6) * 256 + sec[pa++]];
                            }
                            if (dir < 0 || dir >= aqui) throw Roto();
                            cerca[sig] = dir; sig = (sig + 1) & 3; igual[(int)(dir % 768)] = dir;
                            if (dir < srcTam)
                            {
                                int k = (int)Math.Min(z, srcTam - dir);
                                original.Seek(srcPos + dir, SeekOrigin.Begin);
                                Lee(original, dst, t, k);
                                t += k; z -= k; dir += k;
                            }
                            int o = (int)(dir - srcTam);
                            while (z-- > 0) dst[t++] = dst[o++];
                        }
                    }
                }
                if (t != tam || ((w & 4) != 0 && Adler(dst, t) != suma)) throw Roto();
                salida(dst, t);
            }
        }
    }

    // ------------------------------------------------------------ el trabajo real
    public class Motor
    {
        public const string Cpk = "GAME.cpk";
        public const string Copia = "GAME.cpk.japones";      // el original, guardado al lado
        public const string Temporal = "GAME.cpk.parcial";   // solo existe mientras se instala
        public const string TemporalCopia = "GAME.cpk.japones.parcial";
        public const string Otro = "GAME.cpk.anterior";      // otro parche que hubiera antes

        readonly Parche P;
        public Progreso Avance = delegate { };
        public volatile bool Cancelado;
        public Func<bool> EmuladorAbierto = Buscador.EmuladorAbierto;
        public Func<string, long> EspacioLibre = LibreEn;

        public Motor(Parche p) { P = p; }

        static long LibreEn(string dir)
        {
            try { return new DriveInfo(Path.GetPathRoot(Path.GetFullPath(dir))).AvailableFreeSpace; }
            catch (Exception) { return long.MaxValue; }      // unidad de red: no se puede saber
        }

        static long Tam(string f) { return File.Exists(f) ? new FileInfo(f).Length : -1; }

        // Vistazo rápido, por tamaño. Antes de cambiar nada se comprueba el SHA-256.
        public Estado Mirar(string data)
        {
            long t = Tam(Path.Combine(data, Cpk));
            if (t < 0) return Tam(Path.Combine(data, Copia)) == P.TamOriginal ? Estado.Japones : Estado.NoEncontrado;
            if (t == P.TamOriginal) return Estado.Japones;
            if (t == P.TamResultado) return Estado.Castellano;
            if (P.Anteriores.ContainsValue(t)) return Estado.CastellanoAnterior;
            return Estado.Desconocido;
        }

        // Archivos con el tamaño del original, tengan el nombre que tengan
        // (GAME.cpk_bak, «GAME - copia.cpk»…), en data y en la carpeta del juego.
        public List<string> Candidatos(string data)
        {
            var l = new List<string>();
            string copia = Path.Combine(data, Copia);
            if (Tam(copia) == P.TamOriginal) l.Add(copia);
            foreach (string c in new[] { data, Path.GetDirectoryName(data) })
                try
                {
                    foreach (string f in Directory.GetFiles(c))
                    {
                        string n = Path.GetFileName(f);
                        if (n.Equals(Cpk, StringComparison.OrdinalIgnoreCase) || n.EndsWith(".parcial") || f == copia) continue;
                        if (Tam(f) == P.TamOriginal) l.Add(f);
                    }
                }
                catch (Exception) { }
            return l;
        }

        public bool HayCopia(string data) { return Candidatos(data).Count > 0; }

        // GAME.cpk original elegido a mano (puede estar en otra carpeta o disco).
        public string Elegido;
        public bool PareceOriginal(string f) { return Tam(f) == P.TamOriginal; }

        // Deja el japonés, ya comprobado, guardado como GAME.cpk.japones.
        bool AsegurarCopia(string data, int desde, int hasta)
        {
            string copia = Path.Combine(data, Copia);
            foreach (string f in Candidatos(data))
            {
                if (Sha(f, "Comprobando el original guardado", desde, hasta) != P.ShaOriginal) continue;
                if (f != copia) { Apartar(copia); File.Move(f, copia); }
                return true;
            }
            if (Elegido == null) return false;
            if (!PareceOriginal(Elegido) || Sha(Elegido, "Comprobando el archivo elegido", desde, hasta) != P.ShaOriginal)
                throw new Aviso("El archivo que has elegido no es el GAME.cpk japonés original de la versión 01.00. No he cambiado nada.");
            Espacio(data, P.TamOriginal + P.TamResultado);
            string tmp = Path.Combine(data, TemporalCopia);
            try
            {
                using (var o = new FileStream(Elegido, FileMode.Open, FileAccess.Read, FileShare.Read, 1, FileOptions.SequentialScan))
                using (var d = new FileStream(tmp, FileMode.Create, FileAccess.Write, FileShare.None, 1))
                {
                    var b = new byte[4 << 20]; int n;
                    while ((n = o.Read(b, 0, b.Length)) > 0) { Parar(); d.Write(b, 0, n); Avance("Guardando el original", hasta); }
                    d.Flush(true);
                }
                if (Sha(tmp, "Comprobando la copia", hasta, hasta) != P.ShaOriginal) throw new Aviso("El original no se ha copiado bien. No he cambiado nada.");
                Apartar(copia); File.Move(tmp, copia);
            }
            finally { if (File.Exists(tmp)) Borrar(tmp); }
            return true;
        }

        static void Apartar(string f) { if (File.Exists(f)) File.Move(f, NombreLibre(f + ".otro")); }

        void Espacio(string data, long hace)
        {
            hace += 64L << 20;
            if (EspacioLibre(data) < hace)
                throw new Aviso("Falta espacio en el disco del juego: hacen falta unos " + Math.Ceiling(hace / 1e8) / 10 + " GB libres.");
        }

        // Si un corte de luz dejó la instalación a medias, el juego vuelve a su sitio.
        public bool Recuperar(string data)
        {
            string cpk = Path.Combine(data, Cpk), copia = Path.Combine(data, Copia), tmp = Path.Combine(data, Temporal), tmp2 = Path.Combine(data, TemporalCopia);
            bool algo = false;
            if (File.Exists(tmp2)) { Borrar(tmp2); algo = true; }
            if (!File.Exists(cpk) && File.Exists(copia)) { File.Move(copia, cpk); algo = true; }
            if (File.Exists(tmp)) { Borrar(tmp); algo = true; }
            return algo;
        }

        void Parar() { if (Cancelado) throw new OperationCanceledException(); }

        public string Sha(string f, string paso, int desde, int hasta)
        {
            using (var h = new SHA256CryptoServiceProvider())
            using (var s = new FileStream(f, FileMode.Open, FileAccess.Read, FileShare.Read, 1, FileOptions.SequentialScan))
            {
                var b = new byte[4 << 20]; long hecho = 0; int n;
                while ((n = s.Read(b, 0, b.Length)) > 0)
                {
                    Parar();
                    h.TransformBlock(b, 0, n, null, 0); hecho += n;
                    Avance(paso, desde + (int)(hecho * (hasta - desde) / Math.Max(1, s.Length)));
                }
                h.TransformFinalBlock(b, 0, 0);
                return Hex(h.Hash);
            }
        }

        static string Hex(byte[] b) { return BitConverter.ToString(b).Replace("-", ""); }

        static void Borrar(string f) { File.SetAttributes(f, FileAttributes.Normal); File.Delete(f); }

        static string NombreLibre(string f)
        {
            if (!File.Exists(f)) return f;
            for (int i = 2; ; i++) if (!File.Exists(f + i)) return f + i;
        }

        void Preparar(string data)
        {
            if (EmuladorAbierto()) throw new Aviso("Vita3K está abierto. Ciérralo del todo y vuelve a pulsar el botón.");
            string cpk = Path.Combine(data, Cpk);
            if (!File.Exists(cpk)) return;
            // ¿Lo tiene cogido otro programa?
            using (new FileStream(cpk, FileMode.Open, FileAccess.Read, FileShare.None)) { }
        }

        public void Instalar(string data)
        {
            Preparar(data);
            Recuperar(data);
            string cpk = Path.Combine(data, Cpk), copia = Path.Combine(data, Copia), tmp = Path.Combine(data, Temporal);

            if (Tam(P.Ruta) != P.TamXdelta || Sha(P.Ruta, "Comprobando el parche", 0, 2) != P.ShaXdelta)
                throw new Aviso("El archivo del parche no está completo. Vuelve a descargar el instalador.");

            // ¿Qué hay ahora mismo?
            Estado e = Mirar(data);
            if (e != Estado.Desconocido && e != Estado.NoEncontrado)
            {
                string sha = Sha(cpk, "Comprobando tu juego", 2, 20);
                if (sha == P.ShaOriginal) e = Estado.Japones;
                else if (sha == P.ShaResultado) e = Estado.Castellano;
                else if (P.Anteriores.ContainsKey(sha)) e = Estado.CastellanoAnterior;
                else e = Estado.Desconocido;
            }
            if (e == Estado.Castellano) return;

            string fuente = cpk;
            if (e != Estado.Japones)
            {
                if (!AsegurarCopia(data, 20, 38))
                    throw new Aviso("Tu GAME.cpk no es el japonés original de la versión 01.00: puede llevar otro parche o estar dañado. No he cambiado nada.\n\n" + Reinstalar(P));
                fuente = copia;
            }

            Espacio(data, P.TamResultado);

            try
            {
                Crear(fuente, tmp);
                Parar();
                // Hasta aquí el juego no se ha tocado. Ahora solo se cambian nombres.
                if (e == Estado.Japones)
                {
                    if (File.Exists(copia)) File.Move(copia, NombreLibre(Path.Combine(data, Otro)));
                    File.Move(cpk, copia);
                    try { File.Move(tmp, cpk); }
                    catch (Exception) { File.Move(copia, cpk); throw; }
                }
                else Cambiar(data, tmp, e == Estado.CastellanoAnterior);
            }
            finally { if (File.Exists(tmp)) Borrar(tmp); }
            Avance("Listo", 100);
        }

        public static string Reinstalar(Parche p)
        {
            return "Si guardaste el original, elígelo con el botón. Si no, reinstala el juego japonés en Vita3K, pero copia antes tus partidas: están en ux0\\user\\00\\savedata\\" + p.TitleId + ".";
        }

        // Pone `nuevo` como GAME.cpk. Lo que había se borra solo si es nuestro.
        void Cambiar(string data, string nuevo, bool esNuestro)
        {
            string cpk = Path.Combine(data, Cpk), viejo = NombreLibre(Path.Combine(data, Otro));
            bool habia = File.Exists(cpk);
            if (habia) File.Move(cpk, viejo);
            try { File.Move(nuevo, cpk); }
            catch (Exception) { if (habia) File.Move(viejo, cpk); throw; }
            if (habia && esNuestro) Borrar(viejo);
        }

        void Crear(string fuente, string tmp)
        {
            using (var h = new SHA256CryptoServiceProvider())
            {
                using (var o = new FileStream(fuente, FileMode.Open, FileAccess.Read, FileShare.Read, 1 << 16, FileOptions.RandomAccess))
                using (var x = new FileStream(P.Ruta, FileMode.Open, FileAccess.Read, FileShare.Read, 1 << 16))
                using (var s = new FileStream(tmp, FileMode.Create, FileAccess.Write, FileShare.None, 1 << 16))
                {
                    long hecho = 0;
                    Vcdiff.Aplicar(o, x, delegate(byte[] b, int n)
                    {
                        Parar();
                        s.Write(b, 0, n); h.TransformBlock(b, 0, n, null, 0); hecho += n;
                        Avance("Creando la versión en castellano", 40 + (int)(hecho * 58 / P.TamResultado));
                    });
                    s.Flush(true);
                }
                h.TransformFinalBlock(new byte[0], 0, 0);
                if (Tam(tmp) != P.TamResultado || Hex(h.Hash) != P.ShaResultado)
                    throw new Aviso("El archivo creado no coincide con el esperado, así que lo he descartado. Tu juego sigue como estaba.");
            }
        }

        public void Restaurar(string data)
        {
            Preparar(data);
            Recuperar(data);
            string cpk = Path.Combine(data, Cpk), copia = Path.Combine(data, Copia);
            Estado e = Mirar(data);
            if (e == Estado.Japones && Sha(cpk, "Comprobando tu juego", 0, 45) == P.ShaOriginal) return;
            bool habia = File.Exists(copia);
            if (!AsegurarCopia(data, 45, 75))
                throw new Aviso(habia ? "El original guardado está dañado, así que no lo he usado. El juego sigue como estaba."
                    : "No encuentro el original guardado. " + Reinstalar(P));
            bool nuestro = false;
            if (e == Estado.Castellano || e == Estado.CastellanoAnterior)
            {
                string sha = Sha(cpk, "Comprobando tu juego", 75, 99);
                nuestro = sha == P.ShaResultado || P.Anteriores.ContainsKey(sha);
            }
            Cambiar(data, copia, nuestro);
            Avance("Listo", 100);
        }
    }

    // ----------------------------------------------------- encontrar el juego solo
    public static class Buscador
    {
        public static bool EmuladorAbierto()
        {
            foreach (Process p in Process.GetProcesses())
                using (p) if (p.ProcessName.StartsWith("Vita3K", StringComparison.OrdinalIgnoreCase)) return true;
            return false;
        }

        // Acepta la carpeta de Vita3K, la de datos, ux0, app, PCSG... o data.
        public static string DesdeCarpeta(string c, string id)
        {
            if (string.IsNullOrEmpty(c)) return null;
            string app = Path.Combine("app", id, "data");
            var raices = new List<string>(); raices.Add(c);
            string pref = PrefPath(c); if (pref != null) raices.Add(pref);
            raices.Add(Path.Combine(c, "portable", "fs"));
            raices.Add(Path.Combine(c, "Vita3K"));
            foreach (string r in raices)
                foreach (string s in new[] { Path.Combine("ux0", app), app, Path.Combine(id, "data"), "data", "" })
                    try
                    {
                        string d = Path.GetFullPath(Path.Combine(r, s));
                        if (d.IndexOf(id, StringComparison.OrdinalIgnoreCase) < 0) continue;
                        if (Directory.Exists(d) && Directory.GetFiles(d, "*.cpk*").Length > 0) return d;
                    }
                    catch (Exception) { }
            return null;
        }

        public static readonly Dictionary<string, string> Saga = new Dictionary<string, string> {
            { "PCSG00272", "Haunted Dark Bridal (Limited V Edition)" }, { "PCSG00476", "MORE,BLOOD" }, { "PCSG00472", "VANDEAD CARNIVAL" },
            { "PCSG00530", "DARK FATE" }, { "PCSG00826", "LUNATIC PARADE" }, { "PCSG00910", "LOST EDEN" } };

        // ¿Hay en esa carpeta otro juego de la saga? Devuelve su nombre.
        public static string OtroJuego(string c, string id)
        {
            foreach (var j in Saga) if (j.Key != id && DesdeCarpeta(c, j.Key) != null) return j.Value + " (" + j.Key + ")";
            return null;
        }

        static string PrefPath(string c)
        {
            try
            {
                string f = Path.Combine(c, "config.yml");
                if (!File.Exists(f)) return null;
                foreach (string l in File.ReadAllLines(f, Encoding.UTF8))
                    if (l.StartsWith("pref-path:"))
                    {
                        string v = l.Substring(10).Trim();
                        if (v.Length > 1 && v[0] == '"') v = v.Trim('"').Replace("\\\\", "\\");
                        v = v.Trim('\'').Replace('/', '\\');
                        return v.Length == 0 ? null : Path.Combine(c, v);
                    }
            }
            catch (Exception) { }
            return null;
        }

        static readonly string[] Saltar = { "windows", "$recycle.bin", "system volume information", "node_modules",
            "appdata", "programdata", ".git", "windowsapps", "ux0" };

        // Primero los sitios normales; después busca Vita3K.exe, con límite de tiempo.
        public static List<string> Buscar(string id, int segundos, List<string> otros)
        {
            var res = new List<string>();
            string rom = Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData);
            Anadir(res, DesdeCarpeta(Path.Combine(rom, "Vita3K", "Vita3K"), id));
            Anadir(otros, OtroJuego(Path.Combine(rom, "Vita3K", "Vita3K"), id));
            Anadir(res, DesdeCarpeta(Path.Combine(rom, "Vita3K"), id));
            string loc = Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData);
            Anadir(res, DesdeCarpeta(Path.Combine(loc, "Vita3K"), id));

            var cola = new Queue<KeyValuePair<string, int>>();
            string yo = Environment.GetFolderPath(Environment.SpecialFolder.UserProfile);
            cola.Enqueue(new KeyValuePair<string, int>(yo, 4));
            foreach (DriveInfo u in DriveInfo.GetDrives())
                try { if (u.DriveType == DriveType.Fixed && u.IsReady) cola.Enqueue(new KeyValuePair<string, int>(u.RootDirectory.FullName, 5)); }
                catch (Exception) { }
            var reloj = Stopwatch.StartNew();
            while (cola.Count > 0 && reloj.Elapsed.TotalSeconds < segundos)
            {
                var a = cola.Dequeue();
                try
                {
                    if (File.Exists(Path.Combine(a.Key, "Vita3K.exe")) || Directory.Exists(Path.Combine(a.Key, "ux0", "app")))
                    {
                        Anadir(res, DesdeCarpeta(a.Key, id));
                        Anadir(otros, OtroJuego(a.Key, id));
                    }
                    if (a.Value == 0) continue;
                    foreach (string d in Directory.GetDirectories(a.Key))
                    {
                        if (Array.IndexOf(Saltar, Path.GetFileName(d).ToLowerInvariant()) >= 0) continue;
                        if ((File.GetAttributes(d) & FileAttributes.ReparsePoint) != 0) continue;
                        cola.Enqueue(new KeyValuePair<string, int>(d, a.Value - 1));
                    }
                }
                catch (Exception) { }
            }
            return res;
        }

        static void Anadir(List<string> l, string d)
        {
            if (d == null) return;
            foreach (string x in l) if (string.Equals(x, d, StringComparison.OrdinalIgnoreCase)) return;
            l.Add(d);
        }
    }

    // ------------------------------------------------------------------- ventana
    // Botón que se sigue leyendo cuando está desactivado.
    public class Boton : Button
    {
        protected override void OnPaint(PaintEventArgs e)
        {
            if (Enabled) { base.OnPaint(e); return; }
            using (var b = new SolidBrush(BackColor)) e.Graphics.FillRectangle(b, ClientRectangle);
            using (var l = new Pen(Color.FromArgb(104, 80, 130))) e.Graphics.DrawRectangle(l, 0, 0, Width - 1, Height - 1);
            TextRenderer.DrawText(e.Graphics, Text, Font, ClientRectangle, Color.FromArgb(168, 148, 190),
                TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
        }
    }

    public class Ventana : Form
    {
        [DllImport("user32.dll")] static extern bool SetProcessDPIAware();

        const string Web = "https://github.com/liln0e/diabolik-lovers-vita-es";
        static readonly Color Rosa = Color.FromArgb(255, 122, 182), Lila = Color.FromArgb(199, 125, 255),
            Fondo = Color.FromArgb(27, 16, 41), Claro = Color.FromArgb(255, 232, 245), Panel = Color.FromArgb(46, 28, 68);

        readonly Parche P;
        readonly ComboBox lista = new ComboBox();
        readonly Label estado = new Label(), detalle = new Label();
        readonly ProgressBar barra = new ProgressBar();
        readonly Boton instalar, volver, elegir, ayuda;
        Motor motor;
        bool ocupado, sinActivar, pedirOriginal;
        string otroJuego, elegido;
        string ultimoError = "";

        protected override bool ShowWithoutActivation { get { return sinActivar; } }

        public Ventana(string carpeta)
        {
            P = Parche.Leer(carpeta);
            motor = new Motor(P);
            SuspendLayout();
            Text = "Diabolik Lovers en castellano"; ClientSize = new Size(620, 430);
            FormBorderStyle = FormBorderStyle.FixedSingle; MaximizeBox = false;
            StartPosition = FormStartPosition.CenterScreen; BackColor = Fondo; ForeColor = Claro;
            Font = new Font("Segoe UI", 10F); DoubleBuffered = true;

            Texto(new Label(), "Diabolik Lovers en castellano", 28, 20, 564, 40, new Font("Segoe UI Semibold", 20F), Rosa);
            Texto(new Label(), P.Juego + "  ·  " + P.Version + "  ·  Vita3K", 30, 62, 560, 24, Font, Lila);
            Texto(new Label(), "Carpeta del juego", 30, 104, 300, 22, Font, Claro);
            lista.SetBounds(30, 128, 430, 28); lista.DropDownStyle = ComboBoxStyle.DropDownList;
            lista.BackColor = Panel; lista.ForeColor = Claro; lista.FlatStyle = FlatStyle.Flat;
            lista.AccessibleName = "Carpeta del juego"; lista.TabIndex = 2;
            lista.DrawMode = DrawMode.OwnerDrawFixed; lista.ItemHeight = Font.Height + 4;
            lista.DrawItem += delegate(object s, DrawItemEventArgs e)
            {
                bool marcado = (e.State & DrawItemState.Selected) != 0 && (e.State & DrawItemState.ComboBoxEdit) == 0;
                using (var b = new SolidBrush(marcado ? Color.FromArgb(90, 50, 120) : Panel)) e.Graphics.FillRectangle(b, e.Bounds);
                if (e.Index >= 0) TextRenderer.DrawText(e.Graphics, Corta((string)lista.Items[e.Index]), Font, e.Bounds, Claro,
                    TextFormatFlags.PathEllipsis | TextFormatFlags.VerticalCenter | TextFormatFlags.Left | TextFormatFlags.NoPrefix);
            };
            lista.SelectedIndexChanged += delegate { Refrescar(); };
            Controls.Add(lista);
            elegir = Crear("Elegir carpeta…", 470, 126, 120, 31, false, 3);
            elegir.Click += delegate { Elegir(); };
            Texto(estado, "", 30, 176, 560, 30, new Font("Segoe UI Semibold", 13F), Claro);
            Texto(detalle, "", 30, 208, 560, 74, Font, Claro);
            barra.SetBounds(30, 288, 560, 14); barra.Visible = false; Controls.Add(barra);
            instalar = Crear("Instalar en castellano", 30, 318, 330, 50, true, 0);
            instalar.Click += delegate { if (ocupado) { motor.Cancelado = true; detalle.Text = "Cancelando…"; } else if (!pedirOriginal || ElegirOriginal()) Lanzar(true); };
            volver = Crear("Volver al japonés", 372, 318, 218, 50, false, 1);
            volver.Click += delegate { Lanzar(false); };
            ayuda = Crear("Ayuda y fallos", 30, 384, 140, 30, false, 4);
            ayuda.Click += delegate { Ayuda(); };
            Texto(new Label(), "Parche de fans, gratis. Tus partidas no se tocan.", 184, 388, 406, 24, new Font("Segoe UI", 9F), Lila);
            Ocupar(false); instalar.Enabled = volver.Enabled = false;
            estado.Text = "Buscando el juego…";
            // Al final, con todo colocado: así Windows agranda también la ventana en pantallas al 125-300 %.
            AutoScaleDimensions = new SizeF(96F, 96F); AutoScaleMode = AutoScaleMode.Dpi;
            ResumeLayout(false); PerformAutoScale();
            FormClosing += delegate(object s, FormClosingEventArgs e)
            {
                if (!ocupado) return;
                e.Cancel = true; motor.Cancelado = true; detalle.Text = "Cancelando… Ya puedes cerrar en un momento.";
            };
        }

        // En la lista basta la carpeta de Vita3K: el final es igual en todas.
        string Corta(string d)
        {
            string fin = Path.Combine("ux0", "app", P.TitleId, "data");
            return d.EndsWith("\\" + fin, StringComparison.OrdinalIgnoreCase) ? d.Substring(0, d.Length - fin.Length - 1) : d;
        }

        void Texto(Label l, string t, int x, int y, int w, int h, Font f, Color c)
        {
            l.Text = t; l.SetBounds(x, y, w, h); l.Font = f; l.ForeColor = c; l.BackColor = Color.Transparent;
            l.UseMnemonic = false; Controls.Add(l);
        }

        Boton Crear(string t, int x, int y, int w, int h, bool principal, int tab)
        {
            var b = new Boton(); b.Text = t; b.SetBounds(x, y, w, h); b.FlatStyle = FlatStyle.Flat; b.TabIndex = tab;
            b.BackColor = principal ? Rosa : Panel; b.ForeColor = principal ? Fondo : Claro;
            b.FlatAppearance.BorderColor = principal ? Rosa : Lila;
            if (principal) b.Font = new Font("Segoe UI Semibold", 13F);
            b.EnabledChanged += delegate { b.BackColor = b.Enabled && principal ? Rosa : Panel; };
            Controls.Add(b); return b;
        }

        protected override void OnPaintBackground(PaintEventArgs e)
        {
            using (var g = new LinearGradientBrush(ClientRectangle, Fondo, Color.FromArgb(74, 28, 84), 60F))
                e.Graphics.FillRectangle(g, ClientRectangle);
        }

        protected override void OnShown(EventArgs e) { base.OnShown(e); if (!sinActivar) Buscar(); }

        void Buscar()
        {
            var w = new BackgroundWorker();
            w.DoWork += delegate(object s, DoWorkEventArgs a) { var otros = new List<string>(); a.Result = Buscador.Buscar(P.TitleId, 12, otros); if (otros.Count > 0) otroJuego = otros[0]; };
            w.RunWorkerCompleted += delegate(object s, RunWorkerCompletedEventArgs a)
            {
                if (a.Error == null) foreach (string d in (List<string>)a.Result) if (!lista.Items.Contains(d)) lista.Items.Add(d);
                if (lista.Items.Count > 0 && lista.SelectedIndex < 0)
                {
                    // Si hay varios juegos instalados, primero el que falta por parchear.
                    int i = 0;
                    for (int k = lista.Items.Count - 1; k >= 0; k--) if (motor.Mirar((string)lista.Items[k]) != Estado.Castellano) i = k;
                    lista.SelectedIndex = i;
                }
                else Refrescar();
            };
            w.RunWorkerAsync();
        }

        public void Poner(string data) { if (!lista.Items.Contains(data)) lista.Items.Add(data); lista.SelectedItem = data; }

        void Elegir()
        {
            using (var f = new FolderBrowserDialog())
            {
                f.Description = "Elige la carpeta de Vita3K o la carpeta " + P.TitleId + " del juego."; f.ShowNewFolderButton = false;
                if (f.ShowDialog(this) != DialogResult.OK) return;
                string d = Buscador.DesdeCarpeta(f.SelectedPath, P.TitleId);
                string otro = d == null ? Buscador.OtroJuego(f.SelectedPath, P.TitleId) : null;
                if (otro != null) MessageBox.Show(this, SoloPara(otro), Text, MessageBoxButtons.OK, MessageBoxIcon.Information);
                else if (d == null) MessageBox.Show(this, "Ahí no está el juego.\n\nEn Vita3K, clic derecho en el juego y abre su carpeta: es la que se llama " + P.TitleId + ".", Text, MessageBoxButtons.OK, MessageBoxIcon.Information);
                else Poner(d);
            }
        }

        string SoloPara(string otro) { return "Tienes " + otro + ", pero este parche es solo para " + P.Juego + ", " + P.TitleId + "."; }

        // Para quien viene de otro parche y guardó su GAME.cpk japonés.
        bool ElegirOriginal()
        {
            using (var f = new OpenFileDialog())
            {
                f.Title = "Elige tu GAME.cpk japonés original"; f.Filter = "GAME.cpk y copias|*cpk*|Todos los archivos|*.*";
                if (f.ShowDialog(this) != DialogResult.OK) return false;
                if (!motor.PareceOriginal(f.FileName))
                {
                    MessageBox.Show(this, "Ese archivo no es el GAME.cpk japonés original: no tiene el mismo tamaño.\n\n" + Motor.Reinstalar(P), Text, MessageBoxButtons.OK, MessageBoxIcon.Information);
                    return false;
                }
                elegido = f.FileName; return true;
            }
        }

        void Refrescar()
        {
            if (ocupado) return;
            pedirOriginal = false; elegido = null;
            string d = lista.SelectedItem as string;
            instalar.Text = "Instalar en castellano";
            if (d == null)
            {
                estado.Text = "No encuentro el juego";
                detalle.Text = otroJuego != null ? SoloPara(otroJuego) + " Si también lo tienes, pulsa «Elegir carpeta…»."
                    : "Instala el juego japonés (" + P.TitleId + ") en Vita3K. Si ya lo tienes, pulsa «Elegir carpeta…» y elige la carpeta de Vita3K.";
                instalar.Enabled = volver.Enabled = false; return;
            }
            Estado e = motor.Mirar(d); bool copia = motor.HayCopia(d);
            volver.Enabled = copia && e != Estado.Japones; instalar.Enabled = true;
            switch (e)
            {
                case Estado.Japones:
                    estado.Text = "Juego encontrado, en japonés";
                    detalle.Text = "Cierra Vita3K y pulsa «Instalar». Tu original se guarda al lado y puedes volver a él cuando quieras."; break;
                case Estado.Castellano:
                    estado.Text = "El parche ya está puesto";
                    detalle.Text = "Abre Vita3K y juega." + (copia ? "" : " No veo el original guardado: para volver al japonés tendrías que reinstalar el juego.");
                    instalar.Enabled = false; break;
                case Estado.CastellanoAnterior:
                    estado.Text = "Tienes una versión anterior del parche";
                    detalle.Text = "Pulsa «Actualizar» para poner la nueva."; instalar.Text = "Actualizar"; if (!copia) PedirOriginal(); break;
                default:
                    estado.Text = e == Estado.NoEncontrado ? "Falta el GAME.cpk del juego" : "Este GAME.cpk no es el original";
                    if (copia) detalle.Text = "He encontrado al lado lo que parece el japonés original. Pulsa «Instalar» y lo compruebo antes de usarlo." +
                        (e == Estado.NoEncontrado ? "" : " Lo que hay ahora se conserva como " + Motor.Otro + ".");
                    else { detalle.Text = "Puede llevar otro parche, como el inglés. " + Motor.Reinstalar(P); PedirOriginal(); }
                    break;
            }
        }

        void PedirOriginal() { pedirOriginal = true; instalar.Text = "Elegir mi GAME.cpk original…"; }

        void Ocupar(bool si)
        {
            ocupado = si; barra.Visible = si; barra.Value = 0; lista.Enabled = elegir.Enabled = ayuda.Enabled = !si;
            if (si) { instalar.Text = "Cancelar"; instalar.Enabled = true; volver.Enabled = false; }
        }

        void Lanzar(bool poner)
        {
            string d = (string)lista.SelectedItem;
            motor = new Motor(P); motor.Elegido = elegido;
            Ocupar(true); estado.Text = poner ? "Instalando…" : "Volviendo al japonés…"; detalle.Text = "";
            var w = new BackgroundWorker(); w.WorkerReportsProgress = true;
            int ultimo = -1;
            motor.Avance = delegate(string paso, int pct) { if (pct != ultimo) { ultimo = pct; w.ReportProgress(Math.Max(0, Math.Min(100, pct)), paso); } };
            w.ProgressChanged += delegate(object s, ProgressChangedEventArgs a)
            {
                barra.Value = a.ProgressPercentage;
                if (!motor.Cancelado) detalle.Text = a.UserState + "… " + a.ProgressPercentage + " %";
            };
            w.DoWork += delegate { if (poner) motor.Instalar(d); else motor.Restaurar(d); };
            w.RunWorkerCompleted += delegate(object s, RunWorkerCompletedEventArgs a)
            {
                Ocupar(false); Refrescar();
                if (a.Error == null)
                {
                    estado.Text = poner ? "¡Listo! Ya está en castellano" : "Hecho: el juego vuelve a estar en japonés";
                    if (poner) detalle.Text = "Abre Vita3K y juega.\n• Al guardar la partida, ✕ acepta y ○ cancela.\n• Si los fondos salen negros, pon Vulkan y resolución 1× en los ajustes de Vita3K.";
                }
                else if (a.Error is OperationCanceledException) { estado.Text = "Cancelado"; detalle.Text = "El juego sigue como estaba."; }
                else
                {
                    ultimoError = a.Error.ToString();
                    estado.Text = "No se ha podido terminar"; detalle.Text = "El juego sigue como estaba. Puedes intentarlo otra vez.";
                    MessageBox.Show(this, Explicar(a.Error), Text, MessageBoxButtons.OK, MessageBoxIcon.Warning);
                }
            };
            w.RunWorkerAsync();
        }

        public static string Explicar(Exception e)
        {
            if (e is Aviso) return e.Message;
            if (e is UnauthorizedAccessException) return "Windows no me deja escribir en la carpeta del juego. Si Vita3K está en «Archivos de programa», muévelo a otra carpeta (por ejemplo, Documentos) y prueba otra vez.";
            int hr = Marshal.GetHRForException(e) & 0xFFFF;
            if (hr == 32 || hr == 33) return "Otro programa está usando el GAME.cpk. Cierra Vita3K (mira también en la bandeja del sistema) y prueba otra vez.";
            if (hr == 112 || hr == 39) return "Se ha llenado el disco. Libera espacio y prueba otra vez.";
            return "Ha fallado algo que no esperaba. Pulsa «Ayuda y fallos» para copiar el informe.\n\n" + e.Message;
        }

        // Informe sin datos personales: las rutas se quedan solo en su parte final.
        public static string Limpiar(string t)
        {
            return System.Text.RegularExpressions.Regex.Replace(t, @"(?:[A-Za-z]:|\\\\)\\[^\r\n""'<>|]*\\", @"…\");
        }

        void Ayuda()
        {
            string d = lista.SelectedItem as string;
            var s = new StringBuilder();
            s.AppendLine("Instalador DL castellano, " + P.TitleId + ", " + P.Version);
            s.AppendLine("Windows " + Environment.OSVersion.Version + (Environment.Is64BitProcess ? " x64" : " x86"));
            s.AppendLine("Estado: " + (d == null ? "sin carpeta" : motor.Mirar(d) + ", original guardado: " + (motor.HayCopia(d) ? "sí" : "no")));
            if (d != null && File.Exists(Path.Combine(d, Motor.Cpk))) s.AppendLine("Tamaño de GAME.cpk: " + new FileInfo(Path.Combine(d, Motor.Cpk)).Length);
            if (ultimoError != "") s.AppendLine(Limpiar(ultimoError));
            if (MessageBox.Show(this, "¿Copio un informe del fallo y abro la página para contarlo?\n\nEl informe no lleva tu nombre ni tus carpetas. No se envía nada solo: lo pegas tú si quieres.", Text, MessageBoxButtons.YesNo, MessageBoxIcon.Question) != DialogResult.Yes) return;
            try { Clipboard.SetText(s.ToString()); Process.Start(Web + "/issues"); } catch (Exception) { }
        }

        public static void Abrir(string carpeta)
        {
            SetProcessDPIAware(); Application.EnableVisualStyles();
            Application.Run(new Ventana(carpeta));
        }

        // Para las pruebas: dibuja la ventana en un PNG sin sacarla en pantalla.
        public static void Foto(string carpeta, string data, string png, bool escala)
        {
            if (escala) SetProcessDPIAware();
            Application.EnableVisualStyles();
            using (var v = new Ventana(carpeta))
            {
                v.sinActivar = true; v.ShowInTaskbar = false; v.StartPosition = FormStartPosition.Manual; v.Location = new Point(-9000, -9000);
                v.Show(); if (!string.IsNullOrEmpty(data)) v.Poner(data); else v.Refrescar(); Application.DoEvents();
                using (var b = new Bitmap(v.Width, v.Height)) { v.DrawToBitmap(b, new Rectangle(0, 0, v.Width, v.Height)); b.Save(png); }
            }
        }
    }
}
