# RO HD Encoder

Windows x64. Instalarea se face pentru utilizatorul curent în LocalAppData/Programs/RO HD Encoder. Închide aplicația înainte de actualizare. Repornește installerul pentru înlocuirea versiunii. Installerul publicat include o cheie TMDB, adăugată la compilare din secretul de repository TMDB_API_KEY (nu este în cod). Poți folosi și cheia ta în Setări; ea rămâne în profilul Windows, protejată prin DPAPI. Fără nicio cheie, căutarea trimite titlul și anul la Wikipedia RO. Verifică rezultatul înainte de export.

Preseturile folosesc NVENC P3 și P1, CQ 22, H.264, audio AAC și subtitrare imprimată. CPU folosește x264 veryfast.

Fontul subtitrării: aplicația caută singură Netflix Sans instalat în Windows (pentru toți utilizatorii sau doar pentru contul tău) și îl folosește la fiecare film encodat, preferând greutatea Medium. Fontul nu este inclus în aplicație: este proprietatea Netflix. Poți pune și un fișier .otf sau .ttf Netflix Sans în folderul Fonts lângă executabil. Fără el, subtitrarea folosește Segoe UI. Fontul găsit apare în Setări și în bara de jos.

## Publicare

Pe ramura main, modifică fișierul VERSION la o versiune nouă, de exemplu 0.9.1, odată cu ultimele modificări de cod. GitHub Actions testează aplicația, compilează installerul Windows x64 și publică un release cu tagul corespunzător. Pentru a relua o compilare, alege Actions → Windows installer → Run workflow pe main. Păstrează numărul din release.go sincronizat pentru compilări locale.

## Compilare locală în PowerShell cu Go 1.26.5 pe Windows amd64

    go test .
    go build -ldflags "-s -w -H windowsgui" -o setup/encoder.exe .
    go build -ldflags "-s -w" -o ROHD-Encoder-Setup.exe ./setup

La fiecare instalare, setup-ul descarcă automat pachetul stabil Essentials pentru Windows x64 și verifică suma SHA-256 publicată de Gyan. Este necesară conexiune la internet. Dacă descărcarea sau verificarea eșuează, versiunea instalată anterior rămâne disponibilă. FFmpeg este un proiect separat, vezi https://ffmpeg.org și https://www.gyan.dev/ffmpeg/builds/ pentru distribuție și surse.

## 0.17.3

- Setări › Subtitrare › Corectare: butonul „Corectează subtitrarea automat” (sincronizare cu vocea, replici prea scurte sau suprapuse, alegerea între două subtitrări ale unui episod). E dezactivat implicit: subtitrarea se pune exact cum e fișierul.
- Butoanele de corectare au fost mutate din pagina Automat. Culoare și Fundal stau acum pe același rând.

## 0.17.2

- Seriale: subtitrările din folder se potrivesc după S01E05, chiar dacă numele diferă de cel al episodului („Show.S01E05.WEB.ro.srt” lângă „Show.S01E05.1080p.mkv”). Cele în română au prioritate, cele în engleză doar apar în listă.
- Două subtitrări în română pentru același episod: la export se alege cea care se potrivește cu vocile așa cum e făcută.
- Sincronizarea automată e mult mai prudentă: o subtitrare deja bună rămâne exact cum e. Mută replicile doar dacă potrivirea e clar mai bună în tot episodul, iar viteza (25/24 fps) se schimbă doar cu dovezi clare.
- Episoadele cu tăieturi (recap sau reclame scoase) pot fi sincronizate pe părți.
- OpenSubtitles nu mai aduce subtitrarea altui episod.

## 0.17.1

- Export mai ușor: sincronizarea automată cu vocea ascultă doar câteva bucăți din film, nu mai citește tot fișierul înainte de fiecare export.
- Subtitrările din fișier și cele de pe OpenSubtitles potrivite după amprenta filmului nu mai trec prin sincronizare.
- „Dialog clar” folosește un filtru de nivel mai ușor pentru procesor.

## 0.17.0

- Numele implicit al fișierului pune punct în loc de spații: „The.Dark.Knight.2008.mp4”.
- Seriale: aplicația recunoaște S01E05, s1e5 sau 1x05 în numele fișierului. Numele de ieșire devine „Breaking.Bad.S01E05.mp4” (sau „Breaking Bad - S01E05.mp4” pentru Plex). Titlul și descrierea episodului vin de pe TMDB (în română, altfel în engleză), iar subtitrarea de pe OpenSubtitles se caută pe episod.
- Istoric: după fiecare rundă de export se deschide raportul, cu mărimea înainte și după, economia în procente, durata, sincronizarea și corecturile. Clic pe un rând deschide folderul filmului.
- Verificarea subtitrării în română: ș și ț cu sedilă și literele stricate de codificare (ã, º, þ) se corectează automat; replicile rămase în engleză sunt semnalate cu numărul lor.

## 0.16.0

- Icoane la fiecare opțiune din Setări (viteză, format, rezoluție, mărime, HDR, subtitrare, sunet, foldere, servicii online) și pe butoanele care nu aveau.

## 0.15.0

- Setări reorganizate pe pagini clare, ca în Windows 11: Video, Subtitrare, Sunet, Automat, General. Fiecare opțiune are o explicație scurtă.
- Subtitrare pe pistă separată (fără reencodare): imaginea și sunetul se copiază, exportul durează câteva secunde, HDR10 și Dolby Vision (inclusiv profilul 5) rămân intacte. Subtitrarea se poate opri din player.
- Sincronizare automată cu vocea: înainte de export, aplicația potrivește replicile cu vorbirea (decalaj de până la 90 s și diferențe 25/24/23,976 fps). Butonul „Sincronizează” din Detalii face asta la cerere.
- Căutare de subtitrări în română pe OpenSubtitles (după amprenta fișierului, apoi după titlu și an), automat la filmele fără subtitrare sau cu „Caută online”. Cheia API: din secretul OPENSUBTITLES_API_KEY la compilare sau în Setări › General.
- AV1 (NVIDIA RTX 40 și mai noi, sau procesorul): fișiere cu încă ~20–30% mai mici decât H.265.
- Rezoluție 720p pentru telefon, cu subtitrare mai mare.
- Folder urmărit: filmele copiate acolo se adaugă și se encodează singure.
- Pauză și continuare în timpul encodării.
- Numele fișierului la alegere: Titlu.2014, Titlu (2014) pentru Plex/Jellyfin, titlu-2014 sau titlu_2014 pentru web.
- Insigne la fiecare film pentru sursă și export: 4K, 1080p, 720p, HDR10, HLG, Dolby Vision, Atmos, 5.1, H.265, AV1.

## 0.14.0

- Filmele HDR10, HLG și Dolby Vision 8.1/8.4 nu mai sunt blocate. Implicit HDR-ul se păstrează: H.265 pe 10 biți cu etichetele de culoare ale sursei, iar subtitrarea e ținută la luminozitatea albului de referință (203 niți), ca să nu orbească pe televizor. Opțional, în Export video: conversie corectă în SDR (tone mapping Hable), pentru ecrane obișnuite.
- Dolby Vision: metadatele dinamice se pierd la reencodare; rămâne stratul HDR10 sau HLG. Profilul 5 (fără strat HDR10) rămâne blocat, pentru că ar ieși cu culori greșite.
- Sunet surround original: la filmele 5.1, 7.1 sau Atmos se adaugă a doua pistă lângă cea stereo. E-AC-3 (inclusiv Atmos), AC-3 și AAC se copiază întocmai; TrueHD, DTS, FLAC și PCM devin E-AC-3 5.1 la 640 kbit/s (obiectele Atmos din TrueHD se pierd).
- Previzualizarea filmelor HDR e mereu în SDR.

## 0.13.0

- Fișierul exportat nu mai iese mai mare decât originalul: bitrate-ul video e plafonat la cel al sursei. Cauza era modul de calitate constantă fără plafon, care umfla filmele WEB-DL deja eficiente.
- Mărime țintă în Export video: cel mult cât originalul, 4 GB (stick USB FAT32), 2 GB sau 1 GB. Mărimea estimată apare la fiecare film.
- Folder de export la alegere sau „RO HD” lângă film.
- Corectare automată a subtitrării: replici în ordine, fără suprapuneri, cu timp suficient de citire.
- Dialog clar: la filmele 5.1 vocile sunt aduse în față și volumul e egalizat.
- Alegerea pistei audio în Detalii (se alege automat pista implicită, fără comentariu).
- Stil subtitrare: jos sau mai sus, alb sau galben, contur sau fundal semitransparent.
- Capitolele filmului se păstrează în MP4.

## 0.12.0

- Progresul exportului apare pe butonul din taskbar. La final primești o notificare Windows. Opțional, calculatorul se oprește singur după coadă (comutatorul din bara de jos; poți anula în 90 de secunde).
- Lista de filme rămâne salvată după închidere, actualizare sau pană de curent. „Curăță salvate” scoate filmele terminate.
- Verificare sincronizare: aplicația avertizează când subtitrarea pare făcută pentru altă versiune. În Detalii poți decala subtitrarea cu pași de 0,5 secunde.
- Posterul TMDB este pus în MP4 ca copertă (Explorer, Plex, telefon).
- Previzualizarea merge la orice replică: săgețile stânga/dreapta trec la replica următoare, PgUp/PgDn sar câte 25.
- H.265 (HEVC) opțional în Setări: fișiere cu aproximativ 40% mai mici; H.264 rămâne implicit pentru compatibilitate.
- „Deschide cu RO HD Encoder” în meniul de clic dreapta pentru fișierele video și pe scurtătura de pe desktop; fișierele ajung în fereastra deja deschisă.
- „Deschide folderul” după export.
- Actualizare cu un clic: când apare o versiune nouă, butonul din stânga jos o descarcă și o instalează.

## 0.11.0

Interfață nouă în stil Windows 11: panou de navigare (Filme, Setări), iconițe Segoe Fluent, carduri de setări cu comutatoare, listă de export cu stări colorate și panou cu filmul selectat. Durata fiecărui film apare în listă și la detalii. Căutarea automată a detaliilor este pornită implicit și folosește cheia TMDB inclusă.

## 0.10.0

Subtitrarea folosește automat Netflix Sans instalat în Windows.

Encodare mai rapidă: presetările NVENC decodează pe GPU (NVDEC, cu revenire automată pe CPU pentru codecuri nesuportate), sunetul AAC stereo se copiază fără reencodare în toate presetările, sursele peste 1080p se scalează la 1920×1080 înainte de subtitrare, iar previzualizarea caută direct la prima replică. Echilibrat și Rapid folosesc tune HQ cu adaptive quantization pentru mai puțin banding în scene întunecate.

Interfață optimizată pentru Windows 10 și 11: claritate la orice scalare de ecran (125 %, 150 %, 200 %, monitoare diferite), colțuri netede, Segoe UI Variable pe Windows 11, bară de titlu în culorile aplicației și controale Windows moderne. Iconița din bara de titlu, taskbar și Explorer este randată din SVG la fiecare dimensiune.

## 0.9.0

Butonul Test viteză NVENC apare după alegerea unui film cu subtitrare. Cele trei profiluri NVENC procesează primele 60 de secunde, inclusiv audio și filtrul ASS. Testul șterge mostrele. Estimarea include pornirea FFmpeg și pregătirea subtitrărilor. Scenele ulterioare pot avea altă complexitate.

În Setări poți activa căutarea automată fără cheie. Apasă Gata pentru salvare. Verifică rezultatele Wikipedia înainte de export.

Turbo P1 este implicit la prima instalare. Dacă ai deja preferințe salvate, selectează Turbo P1 în Setări și apasă Gata. Pentru viteză, Turbo omite faststart, folosește o singură umbră, dezactivează cadrele B și copiază sunetul AAC stereo. Pentru MP4 optimizat pentru redare progresivă prin HTTP, alege Rapid sau Echilibrat.
