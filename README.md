# RO HD Encoder

Windows x64. Instalarea se face pentru utilizatorul curent în LocalAppData/Programs/RO HD Encoder. Închide aplicația înainte de actualizare. Repornește installerul pentru înlocuirea versiunii. Cheia TMDB rămâne în profilul Windows, protejată prin DPAPI. Fără cheie, butonul Caută detalii trimite titlul și anul la Wikipedia RO. Verifică rezultatul înainte de export.

Preseturile folosesc NVENC P3 și P1, CQ 22, H.264, audio AAC și subtitrare imprimată. CPU folosește x264 veryfast. Font implicit Segoe UI. Dacă deții fontul original, îl poți pune în Fonts/Netflix Sans Medium.otf lângă executabil după instalare.

## Publicare

Pe ramura main, modifică fișierul VERSION la o versiune nouă, de exemplu 0.9.1, odată cu ultimele modificări de cod. GitHub Actions testează aplicația, compilează installerul Windows x64 și publică un release cu tagul corespunzător. Pentru a relua o compilare, alege Actions → Windows installer → Run workflow pe main. Păstrează numărul din release.go sincronizat pentru compilări locale.

## Compilare locală în PowerShell cu Go 1.26.5 pe Windows amd64

    go test .
    go build -ldflags "-s -w -H windowsgui" -o setup/encoder.exe .
    go build -ldflags "-s -w" -o ROHD-Encoder-Setup.exe ./setup

La fiecare instalare, setup-ul descarcă automat pachetul stabil Essentials pentru Windows x64 și verifică suma SHA-256 publicată de Gyan. Este necesară conexiune la internet. Dacă descărcarea sau verificarea eșuează, versiunea instalată anterior rămâne disponibilă. FFmpeg este un proiect separat, vezi https://ffmpeg.org și https://www.gyan.dev/ffmpeg/builds/ pentru distribuție și surse.

## 0.9.0

Butonul Test viteză NVENC apare după alegerea unui film cu subtitrare. Cele trei profiluri NVENC procesează primele 60 de secunde, inclusiv audio și filtrul ASS. Testul șterge mostrele. Estimarea include pornirea FFmpeg și pregătirea subtitrărilor. Scenele ulterioare pot avea altă complexitate.

În Setări poți activa căutarea automată fără cheie. Apasă Gata pentru salvare. Verifică rezultatele Wikipedia înainte de export.

Turbo P1 este implicit la prima instalare. Dacă ai deja preferințe salvate, selectează Turbo P1 în Setări și apasă Gata. Pentru viteză, Turbo omite faststart, folosește o singură umbră, dezactivează cadrele B și copiază sunetul AAC stereo. Pentru MP4 optimizat pentru redare progresivă prin HTTP, alege Rapid sau Echilibrat.
