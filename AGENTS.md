# RO HD Encoder

## Înainte de modificări

- Verifică ultima versiune de pe GitHub în `iamasproiu/RO-HD-Encoder`, ramura `main`. Citește modificările recente, inclusiv cele făcute de celălalt asistent.
- Într-o clonă locală, verifică `git status --short --branch` și adresa remote, apoi rulează `git fetch origin main`. Pe `main` curat, actualizează cu `git merge --ff-only origin/main`. Pentru o sarcină nouă pe o ramură separată, pornește de la ultimul `origin/main`.
- Pe o ramură de lucru existentă, compară cu `origin/main` și păstrează commiturile și modificările locale. Dacă există conflicte, istoric divergent sau risc de pierdere a muncii, explică situația înainte de integrare. Nu folosi resetări distructive sau force push.
- Dacă lucrezi direct prin conectorul GitHub, citește fișierele la ultimul commit al ramurii vizate și verifică din nou commitul înainte de scriere. Dacă a avansat, reevaluează diferențele.
- Dacă nu poți verifica GitHub, anunță utilizatorul și nu prezenta copia locală drept sincronizată.

## La final

- Testează schimbările relevante și precizează ce ai verificat, ce rămâne netestat și pe ce ramură ai lucrat.
- Publică pe GitHub numai când utilizatorul cere asta. Verifică din nou ramura înainte de publicare. Nu include secrete sau chei API.
- Modifică `VERSION` și versiunea din `release.go` doar pentru o lansare cerută. Schimbarea fișierului `VERSION` pe `main` pornește publicarea installerului prin GitHub Actions.
