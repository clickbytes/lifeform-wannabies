# Projekt LIFE

[Manuskrypt](life.md) bada, jakie obserwacje mogłyby ujawnić współczesną abiogenezę i co da się ustalić na podstawie nierozpoznanych struktur kopalnych. Wersja **0.1.0** z 1 grudnia 2026 r. obejmuje katalog 15 przypadków, analizę czterech stanowisk lub zespołów kopalnych oraz propozycje ponownego zbadania materiału.

## Kompilacja

Projekt używa Pandoca z wbudowanym procesorem cytowań. Do odtworzenia tego wydania wystarczy Pandoc 3.9. Po instalacji uruchom w katalogu projektu poniższe polecenie. Powstanie plik `life.html` do otwarcia w przeglądarce. Kompilacja korzysta z lokalnej bibliografii i działa bez sieci. [Instalacja Pandoca](https://pandoc.org/installing.html) · [Podręcznik](https://pandoc.org/MANUAL.html)

```sh
pandoc --defaults=pandoc.yaml life.md -o life.html
```

Wersję PDF można zapisać z widoku wydruku przeglądarki. Do wymiany tekstu z redakcją można też wybrać `-o life.docx` w tym samym poleceniu.

## Cytowania i kolejne prace

Tekst i metadane pracy znajdują się w [life.md](life.md), rekordy BibTeX w [literatura.bib](literatura.bib), a wspólne ustawienia w [pandoc.yaml](pandoc.yaml). Każda nowa praca może być osobnym plikiem Markdown z własnym tytułem, językiem i datą. W poleceniu kompilacji zmień nazwę wejścia i wyjścia. Pandoc dołączy wyłącznie cytowane pozycje.

Cytowanie pojedynczej pracy ma postać `[@uwins]`, a grupy publikacji `[@dodd; @mcmahon]`. Wpisz identyfikator z pliku BibTeX i umieść cytowanie przy zdaniu, które źródło uzasadnia. Nagłówek „Literatura” i pusty blok o identyfikatorze `refs` w manuskrypcie wyznaczają miejsce bibliografii. Nieznany klucz cytowania powoduje błąd kompilacji.

## Historia wersji

Git przechowuje razem tekst, źródła i konfigurację. Tag `v0.1.0` oznacza pierwszą kompilowalną wersję przeglądu. Przy kolejnym wydaniu zaktualizuj numer i datę w manuskrypcie, zbuduj pracę i oznacz odpowiadający jej commit nowym tagiem. Historię zmian treści można odczytać poleceniem `git log -p -- life.md`.
