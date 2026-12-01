# Projekt LIFE

[Manuskrypt](life.md) bada, jakie obserwacje mogłyby ujawnić współczesną abiogenezę i co da się ustalić na podstawie nierozpoznanych struktur kopalnych. Wersja **0.2.0** łączy 15 pozycji katalogu z badaniami nad źródłami węgla, tworzeniem przedziałów, dziedziczeniem, zależnością od gospodarzy, zanikiem i fosylizacją. Zawiera też porównanie harmonogramu pomiarów z archiwum Raman z Omanu oraz model wykrywania krótkotrwałych obiektów.

Plan następnej iteracji zawiera [20 pytań badawczych do v0.3.0](iteracje/plan-v0.3.0.md) wraz z materiałem do sprawdzenia i kryteriami oceny.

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

| Wydanie | Data | Zakres |
|---|---|---|
| `v0.2.0` | 1 grudnia 2026 | Powiązania między etapami, kontrole empiryczne, audyt metadanych i analiza wpływu odstępu między obserwacjami. |
| `v0.1.0` | 1 grudnia 2026 | Katalog 15 przypadków, cztery studia zapisu kopalnego i pierwsza kompilowalna wersja pracy. |

Zmiany w manuskrypcie pomiędzy wydaniami pokazuje `git diff v0.1.0 v0.2.0 -- life.md`. Przy kolejnym wydaniu zaktualizuj numer i datę w pracy, zbuduj ją i oznacz odpowiadający jej commit nowym tagiem.
