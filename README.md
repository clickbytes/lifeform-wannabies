# Projekt LIFE

[Manuskrypt](life.md) bada, jakie obserwacje mogłyby ujawnić współczesną abiogenezę i co da się ustalić na podstawie nierozpoznanych struktur kopalnych. [Wersja 0.5.0](life.md#miedzy-deszczami) obejmuje odpowiedzi na 20 pytań o środowiska lądowe. Zestawia bilans węgla w wodzie źródlanej, odpowiadające sobie struktury suchej i mokrej skorupy, powrót funkcji kropli po suszy oraz archiwalne tomogramy. Dwa przeliczenia pokazują wpływ odstępu między klatkami filmu i los rodzin studzienek po dziesięciu transferach.

[Wersja 0.4.0](life.md#nowe-pomiary-i-kontrole) zawiera wcześniejsze analizy selekcji pęcherzyków i aktywności w odwiercie BA3A. Łączy te wyniki z doświadczeniami nad powstawaniem i konsumpcją mikrożeli, z obrazowaniem tego samego pola w krzemieniu Gunflint i z [wykazem prac cytujących pierwotny opis nanobów](iteracje/cytowania-uwins-v0.4.0.tsv).

[Plan v0.3.0](iteracje/plan-v0.3.0.md) zachowuje pytania i kryteria oceny zapisane przed audytem. Numeracja w manuskrypcie pozwala zestawić plan z wynikami. Stan manuskryptu, od którego zaczynał się audyt, odtwarza polecenie `git show v0.2.0:life.md`.

## Kompilacja

[Plan v0.5.0](iteracje/plan-v0.5.0.md) obejmuje 20 pytań o współczesne środowiska lądowe i ich zapis kopalny. Punktem odniesienia jest wydanie v0.4.0. Aby zbudować plan z bibliografią, uruchom w katalogu projektu `pandoc --defaults=pandoc.yaml iteracje/plan-v0.5.0.md -o iteracje/plan-v0.5.0.html`.

Projekt używa Pandoca z wbudowanym procesorem cytowań. Do odtworzenia tego wydania wystarczy Pandoc 3.9. Po instalacji uruchom w katalogu projektu poniższe polecenie. Powstanie plik `life.html` do otwarcia w przeglądarce. Kompilacja korzysta z lokalnej bibliografii i działa bez sieci. [Instalacja Pandoca](https://pandoc.org/installing.html) · [Podręcznik](https://pandoc.org/MANUAL.html)

```sh
pandoc --defaults=pandoc.yaml life.md -o life.html
```

Wersję PDF można zapisać z widoku wydruku przeglądarki. Do wymiany tekstu z redakcją można też wybrać `-o life.docx` w tym samym poleceniu.

## Cytowania i kolejne prace

Tekst i metadane pracy znajdują się w [life.md](life.md), rekordy BibTeX w [literatura.bib](literatura.bib), a wspólne ustawienia w [pandoc.yaml](pandoc.yaml). Każda nowa praca może być osobnym plikiem Markdown z własnym tytułem, językiem i datą. W poleceniu kompilacji zmień nazwę wejścia i wyjścia. Pandoc dołączy wyłącznie cytowane pozycje.

Cytowanie pojedynczej pracy ma postać `[@uwins]`, a grupy publikacji `[@dodd; @mcmahon]`. Wpisz identyfikator z pliku BibTeX i umieść cytowanie przy zdaniu, które źródło uzasadnia. Nagłówek „Literatura” i pusty blok o identyfikatorze `refs` w manuskrypcie wyznaczają miejsce bibliografii. Nieznany klucz cytowania powoduje błąd kompilacji.

## Odtworzenie obliczeń z v0.4.0

Do kompilacji tekstu wystarczą Pandoc, bibliografia i katalog `ryciny`. Poniższe czynności służą do niezależnego przeliczenia wyników. Ścieżki w poleceniach oznaczają miejsce zapisania pobranych danych.

1. Z depozytu [BioStudies S-MBRS23](https://www.ebi.ac.uk/biostudies/studies/S-MBRS23) pobierz `Raman_spectra_tidy.csv`. SHA-256 użytej wersji wynosi `a42f6606bcd0f1cda9406632d65005d23f23101941ed90ad258fc3341f1a4a82`. Z Pythonem i NumPy 2 wykonaj `python analizy/ba3a.py /sciezka/Raman_spectra_tidy.csv`. Wynik obejmuje liczebności w terminach, próg z kontroli H₂O, powtarzające się profile i kontrolę oznaczeń.
2. Pobierz [wersję 422652 zbioru Dryad](https://datadryad.org/api/v2/versions/422652/download) i rozpakuj archiwum. Z Pythonem 3.10 lub nowszym oraz openpyxl wykonaj `python analizy/pecherzyki.py /sciezka/do/arkuszy`. Skrypt porównuje serie FR1–FR3 z plików `FR1_log.xlsx`, `FR2_log.xlsx` i `FR3_log.xlsx`. Dane absorbancji pochodzą z wierszy 2–97 w arkuszach `drdata` i `seldata`. Pary dawca–biorcy pochodzą z `drcode` i `selcode`. Z zainstalowanym Matplotlib dodaj opcję `--figure ryciny/metnosc-fr.png`, aby odtworzyć wykres. [Opis zbioru i jednostki](https://doi.org/10.5061/dryad.fbg79cp99)

## Odtworzenie obliczeń z v0.5.0

1. Pobierz [film uzupełniający 2](https://pmc-oa-opendata.s3.amazonaws.com/PMC8755537.1/41557_2021_830_MOESM3_ESM.avi). Polecenie `python analizy/film_kropli.py 41557_2021_830_MOESM3_ESM.avi` wymaga Pythona 3, Pillow i NumPy. Skrypt sprawdza sumę SHA-256, odczytuje 192 klatki w oryginalnym rozmiarze i wypisuje liczbę przesunięć początku próbkowania, przy których zarejestrowano każdą z dwóch sekwencji. Jednostką jest przesunięcie w obrębie tego filmu.
2. Na arkuszach FR1–FR3 z Dryad wskazanych powyżej wykonaj `python analizy/pecherzyki.py /sciezka/do/arkuszy --founders`. Wynikiem jest liczba reprezentowanych początkowych studzienek w każdej rundzie obu wariantów. Bez tej opcji skrypt nadal wypisuje wyniki v0.4.0.
3. Dwa bilanse źródeł odtwarza dzielenie DOC z tabeli 1 przez 12. Zmiany odległości w skorupie pochodzą z podpisów na rycinie 4P–Q i odpowiadają wzorowi `100 × (mokra − sucha) / sucha`. [Woda źródlana](https://doi.org/10.3390/life8020011) · [Skorupa glebowa](https://doi.org/10.1016/j.xinn.2025.100947)
4. W depozycie 58161 pobierz pliki G15 Nikon, G15 Versa i DR1. Wskaźniki `gridsize`, `voxelunit` i `voxelsize` w nagłówkach o nazwach podanych w manuskrypcie pozwalają odtworzyć porównanie skal. Wartości w milimetrach pomnóż przez 1000, aby otrzymać mikrometry. [Dane tomograficzne](https://doi.org/10.5281/zenodo.58161)

## Historia wersji

| Wydanie | Data | Zakres |
|---|---|---|
| `v0.5.0` | 1 grudnia 2026 | 20 pytań lądowych, granice stężeń w dwóch źródłach, cztery dopasowane struktury skorupy, 192 klatki podziału, sześć rodowodów studzienek i trzy archiwalne tomogramy. |
| `v0.4.0` | 1 grudnia 2026 | Reanaliza 1337 widm BA3A i trzech serii pęcherzyków, TEP po dializie i w RNA konsumentów, porównanie zdjęcia z tomografią w Mink Mountain, 110 rekordów cytowań Uwins. |
| `v0.3.0` | 1 grudnia 2026 | Wyniki dla 20 pytań, rycina S3C i spis BA3A, historie pojedynczych żeli, kontrola ścian i okaz WF4-1. |
| `v0.2.0` | 1 grudnia 2026 | Powiązania między etapami, kontrole empiryczne, audyt metadanych i analiza wpływu odstępu między obserwacjami. |
| `v0.1.0` | 1 grudnia 2026 | Katalog 15 przypadków, cztery studia zapisu kopalnego i pierwsza kompilowalna wersja pracy. |

Zmiany w manuskrypcie pomiędzy wydaniami pokazuje `git diff v0.4.0 v0.5.0 -- life.md`. Przy kolejnym wydaniu zaktualizuj numer i datę w pracy, zbuduj ją i oznacz odpowiadający jej commit nowym tagiem.
