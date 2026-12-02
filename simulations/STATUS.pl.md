# Czego szukamy i co już wiemy?

Mamy zdjęcia drobin żelu w wodzie morskiej. W osobnym doświadczeniu nagrano podział kropli. Wciąż szukamy odpowiedzi na pytanie o konkretną drobinę w naturze i części, które z niej powstaną. Czy potrafią odtworzyć jej cechę? Jeśli tak, kiedy pojawiła się ta zdolność i czy mogła pochodzić od już żyjącego organizmu? [LIFE v0.6.10](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

[Co to znaczy śledzić jedną drobinę i jej potomków? Przykład i hasła do wyszukania](JAK-CZYTAC.pl.md)

## Czy widać drogę cząstki, zanim pojawi się w miejscu obserwacji?

**Stan dowodów** — mamy część potrzebnych obserwacji.
Wiemy, że cząstki osiadają w pułapce. Jeszcze nie policzyliśmy, przy ilu z nich widać wcześniejszą drogę.

W jednym nagraniu policz wszystkie rozpoznane napływy oraz te, w których widać drogę cząstki. [LIFE](../TODO.md#3-use-gelcam-to-test-how-arrival-looks-in-a-field-record)

Metoda · Residence time and phase-averaged sampling probability

Dostępne · `path-transit`, `frame-capture`

## Czy po zasłonięciu rozpoznajemy tę samą drobinę? Jeśli się rozpadła, czy umiemy wskazać jej części?

**Stan dowodów** — mamy część potrzebnych obserwacji.
W publicznym filmie rozpoznaliśmy pięć paneli z agregatami okrzemkowymi i osobną sekwencję polistyrenową. Brakuje niezależnych ocen tego, co można rozpoznać w krótszym fragmencie.

Porównaj oceny niezależnych osób z filmami o znanym przebiegu, łącznie z odpowiedziami „nie da się rozstrzygnąć”. [LIFE](../simulations/tracking-recovery/README.md#what-the-public-film-contains)

Metoda · Trajectory censoring and split–merge classification

Dostępne · `tracking-recovery`

## Ile podobieństwa między studzienkami wyjaśnia samo przelanie materiału?

**Stan dowodów** — mamy część potrzebnych obserwacji.
W serii FR2 mierzono, ile światła przechodzi przez zawartość całej studzienki z wieloma pęcherzykami. Po uwzględnieniu odczytu tuż po przelaniu materiału wiedza o tym, z której studzienki pochodził wcześniejszy transfer, poprawiła prognozę w 6 z 16 porównań. W rundach G5–G7 grupy selekcyjnej poprawa zmalała z 0,009918 do 0,000273 jednostki absorbancji.

Oszacuj błąd pomiaru i zmienność transferu. Sprawdź prognozę na niezależnej serii z odczytem przed zasileniem i po inkubacji. [LIFE](../simulations/well-carryover/README.md#observed-result)

Metoda · Carryover null with measurement error and whole-family holdout

Dostępne · `well-carryover`

## Czy ten sam żel nadal się przyczepia po wymianie materiału, który dawał mu tę właściwość?

**Stan dowodów** — brakuje rozstrzygającej obserwacji.
W przejrzanych danych brakuje pomiarów siły i wymiany materiału powiązanych z jedną cząstką naturalnego żelu.

Na tej samej cząstce zmierz siłę przyczepności i ustal, jak dużą siłę mógł zapewnić pozostały stary materiał. [LIFE](../TODO.md#5-find-a-natural-gel-with-measured-function-across-material-exchange)

Metoda · Material turnover and a residual-core upper bound on adhesion

Dostępne · `residual-core`

## Czy odrębni potomkowie odtwarzają cechę rodzica, kiedy dostaną nowy materiał?

**Stan dowodów** — brakuje rozstrzygającej obserwacji.
Mamy nagranie podziału kropli oraz osobne dane o całych studzienkach. W badaniach naturalnego żelu brakuje pomiarów, które łączyłyby konkretną drobinę z jej częściami i pokazywały, czy po kolejnym podziale nadal odtwarzają jej cechę.

Prześledź dwie rodziny w tej samej wodzie przez dwa pokolenia. W każdym rozpoznanym fragmencie zmierz osobno stary materiał, nowo dołączony materiał i samą cechę, np. siłę przyczepności. Sprawdź, ile sygnału może wyjaśnić mały stary rdzeń. [LIFE](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

Metoda · Parent-specific trait transmission against dilution and common-environment nulls

Dostępne · `descendant-trait`, `microgel-chamber`

## Czy cecha wraca z przeniesionym materiałem, czy w tym samym miejscu po ponownym zwilżeniu?

**Stan dowodów** — mamy część potrzebnych obserwacji.
Na zdjęciach utrwalonej skorupy glebowej widać część tych samych struktur przed zwilżeniem i po nim. Nadal otwarte jest pytanie, co zachowało ich cechę.

Zamień między miejscami pozostałości materiału i sprawdź, za czym podąża cecha. [LIFE](../life.md#between-rainfall-events)

Metoda · Reciprocal substrate–residue contrasts and registration uncertainty

Dostępne · `site-memory`

## Czy żel mogła wytworzyć żywa komórka? Skąd pochodził materiał, z którego się uformował?

**Stan dowodów** — brakuje rozstrzygającej obserwacji.
Zaobserwowano wydzielanie żelu przez komórkę i transport gotowych cząstek. Pochodzenie niezależnego mechanizmu dziedziczenia pozostaje otwarte.

Prześledź, co dopływało z wodą i co wydzielały pobliskie komórki. Sprawdź, które z tych źródeł mogły dostarczyć gotową drobinę, jej budulec lub zdolność przekazywania cechy. [LIFE](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

Metoda · Source attribution under competing provenance models

Dostępne · `source-attribution`

## Czy zdolność przekazywania cechy powstała podczas obserwacji, czy wtedy po raz pierwszy ją zauważono?

**Stan dowodów** — brakuje rozstrzygającej obserwacji.
W materiałach czterech zespołów brakuje dostępnego nagrania tego samego swobodnego żelu od chwili przed jego pojawieniem się po jego dalszy los.

Porównaj zachowanie tej samej drobiny przed zmianą i po niej. Sprawdź, czy metoda wykryłaby tę zdolność, gdyby drobina miała ją już wcześniej. [LIFE](../life.md#natural-microgel-history)

Metoda · Interval-censored onset against entry, activation and detection-threshold crossing

Dostępne · `onset-history`

## Jak częste mogłyby być zdarzenia, których nasza metoda nie zarejestrowała?

**Stan dowodów** — brakuje rozstrzygającej obserwacji.
Potrafimy policzyć wykrywalność przy zadanych założeniach. Brakuje terenowego pomiaru szansy wykrycia i poprawnego rozpoznania całego zdarzenia.

Określ, co liczymy, jak długo i gdzie szukano oraz jaki odsetek znanych zdarzeń metoda wykrywa. [LIFE](../RESEARCH_PROGRAM.md#questions-that-should-drive-the-next-iteration)

Metoda · Effective volume–time exposure with survival, recovery and classification uncertainty

Dostępne · `effective-exposure`

## Czy minerał, sposób utrwalenia lub przekrój mogą dać obraz podobny do skamieniałości?

**Stan dowodów** — mamy część potrzebnych obserwacji.
Porównano wybrane obrazy i miejsca na okazach. Nie znamy częstości błędnych rozpoznań w określonej kolekcji.

Porównaj znane próbki biologiczne i mineralne w tych samych miejscach i policz pomyłki przy ocenie bez podpowiedzi. [LIFE](../life.md#could-unrecognized-forms-already-be-in-collections)

Metoda · Taphonomic and stereological nulls with same-specimen registration

Dostępne · `preservation-null`
