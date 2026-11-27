# Generator korpusu: buduje dokumenty syntetyczne w Wordzie dla Windows przez automatyzację COM.
# Treść jest wymyślona. Uruchomienie: powershell -NoProfile -ExecutionPolicy Bypass -File build.ps1 [-Only 03]
# Wynik: ..\..\testdata\corpus\word-win\*.docx oraz build.log z wersją Worda.
# Plik musi być zapisany jako UTF-8 z BOM (Windows PowerShell 5.1).
param([string]$Only = '')

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$outDir = Join-Path $root '..\..\testdata\corpus\word-win'
New-Item -ItemType Directory -Force -Path $outDir | Out-Null
$outDir = (Resolve-Path $outDir).ProviderPath
$tmp = Join-Path $env:TEMP 'godocxgo-corpus'
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
$M = [Type]::Missing

# Stałe Worda (wartości wyliczeń z dokumentacji modelu obiektowego).
$wdStory = 6
$sNormal = -1; $sH1 = -2; $sH2 = -3; $sH3 = -4; $sTitle = -63; $sSubtitle = -75; $sCaption = -35
$sBullet = -49; $sBullet2 = -55; $sBullet3 = -56; $sNumber = -50; $sNumber2 = -59; $sNumber3 = -60
$sQuote = -181

# Obraz testowy rysowany tu, żeby korpus nie zależał od cudzych plików.
function New-TestImage([string]$name, [int]$w, [int]$h, [string]$label) {
  Add-Type -AssemblyName System.Drawing
  $p = Join-Path $tmp $name
  $bmp = New-Object System.Drawing.Bitmap $w, $h
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.Clear([System.Drawing.Color]::FromArgb(230, 238, 247))
  $pen = New-Object System.Drawing.Pen ([System.Drawing.Color]::FromArgb(40, 70, 120)), 4
  $g.DrawRectangle($pen, 10, 10, $w - 20, $h - 20)
  $g.DrawEllipse($pen, [int]($w / 2 - 40), [int]($h / 2 - 40), 80, 80)
  $font = New-Object System.Drawing.Font 'Arial', 14
  $g.DrawString($label, $font, [System.Drawing.Brushes]::Black, 20, 20)
  $g.Dispose()
  if ($name -like '*.jpg') { $bmp.Save($p, [System.Drawing.Imaging.ImageFormat]::Jpeg) }
  else { $bmp.Save($p, [System.Drawing.Imaging.ImageFormat]::Png) }
  $bmp.Dispose()
  return $p
}

# Każdy dokument powstaje w osobnym wystąpieniu Worda: awaria jednego nie psuje pozostałych.
$script:word = $null
$script:d = $null
$script:sel = $null
$script:log = @()
function Start-Word {
  $script:word = New-Object -ComObject Word.Application
  $script:word.Visible = $false
  $script:word.DisplayAlerts = 0
  # Nazwa użytkownika Worda jest zmieniana na czas budowy (autorzy zmian śledzonych). Word zapisuje ją od razu,
  # więc po awarii zostałaby zmieniona: oryginał trzymamy w pliku do czasu udanego przywrócenia.
  $keep = Join-Path $tmp 'user.txt'
  if (Test-Path $keep) {
    $saved = Get-Content -Encoding UTF8 $keep
    $script:oldName = $saved[0]; $script:oldInitials = $saved[1]; $script:oldLocal = ($saved[2] -eq 'True')
  } else {
    $script:oldName = $script:word.UserName
    $script:oldInitials = $script:word.UserInitials
    $script:oldLocal = [bool]$script:word.Options.UseLocalUserInfo
    @($script:oldName, $script:oldInitials, [string]$script:oldLocal) | Set-Content -Encoding UTF8 $keep
  }
  # Bez tego Word zalogowany na konto Microsoft podpisuje zmiany i plik nazwą konta, nie UserName.
  $script:word.Options.UseLocalUserInfo = $true
  if ($script:log.Count -eq 0) {
    $script:log += "Word $($script:word.Version) build $($script:word.Build), $(Get-Date -Format 'yyyy-MM-dd')"
  }
  Set-Author 'Autor Testowy' 'AT'
}
function Stop-Word {
  try {
    $script:word.UserName = $script:oldName
    $script:word.UserInitials = $script:oldInitials
    $script:word.Options.UseLocalUserInfo = $script:oldLocal
    $script:word.Quit([ref]0)
    Remove-Item (Join-Path $tmp 'user.txt') -ErrorAction SilentlyContinue
  } catch { $script:log += "zamknięcie Worda: $($_.Exception.Message -replace '\s+', ' ')" }
  $script:word = $null
}

function Set-Author([string]$name, [string]$initials) {
  $script:word.UserName = $name
  $script:word.UserInitials = $initials
}
function New-Doc {
  $script:d = $script:word.Documents.Add()
  $script:d.Activate()
  $script:sel = $script:word.Selection
}
function Style($id) { $script:sel.Style = $script:d.Styles.Item($id) }
function P([string]$text, $style = $sNormal) {
  Style $style
  $script:sel.TypeText($text)
  $script:sel.TypeParagraph()
}
function T([string]$text) { $script:sel.TypeText($text) }
function NL { $script:sel.TypeParagraph() }
function ToEnd { $script:sel.EndKey($wdStory) | Out-Null }
function Table([int]$rows, [int]$cols) {
  Style $sNormal
  $t = $script:d.Tables.Add($script:sel.Range, $rows, $cols)
  $t.Borders.Enable = 1
  return $t
}
function Fill($t, [object[]]$rowsData) {
  for ($r = 0; $r -lt $rowsData.Count; $r++) {
    $row = $rowsData[$r]
    for ($c = 0; $c -lt $row.Count; $c++) {
      if ($null -ne $row[$c]) { $t.Cell($r + 1, $c + 1).Range.Text = [string]$row[$c] }
    }
  }
}
# Właściwości dokumentu są w PowerShellu obiektami późno wiązanymi: dostęp tylko przez InvokeMember.
function Set-DocProp([string]$name, $value) {
  $ct = [System.__ComObject]
  $props = $script:d.BuiltInDocumentProperties
  $item = $ct.InvokeMember('Item', 'GetProperty', $null, $props, @($name))
  $ct.InvokeMember('Value', 'SetProperty', $null, $item, @($value)) | Out-Null
}
function Add-CustomProp([string]$name, [string]$value) {
  $props = $script:d.CustomDocumentProperties
  [System.__ComObject].InvokeMember('Add', 'InvokeMethod', $null, $props, @($name, $false, 4, $value)) | Out-Null
}
# Kontrolka treści na końcu poprzedniego akapitu; zaznaczenie zostaje w pustym akapicie za nią.
function CCAt([int]$type) {
  $r = $script:d.Paragraphs.Item($script:d.Paragraphs.Count - 1).Range
  $r.MoveEnd(1, -1) | Out-Null
  $r.Collapse(0)
  return $script:d.ContentControls.Add($type, $r)
}
function AfterTable { ToEnd; Style $sNormal }
function Save([string]$name, [int]$format = 16) {
  [string]$path = [System.IO.Path]::Combine($outDir, $name)
  $script:d.Fields.Update() | Out-Null
  foreach ($toc in $script:d.TablesOfContents) { $toc.Update() }
  Set-DocProp 'Author' 'Autor Testowy'
  $script:d.SaveAs2($path, $format)
  $script:d.Close([ref]0)
  $script:d = $null
}

# ---------------------------------------------------------------- 01 procedura
function Build-01 {
  New-Doc
  # tabela w nagłówku strony: numer, wydanie, data
  $hdr = $d.Sections.Item(1).Headers.Item(1).Range
  $ht = $d.Tables.Add($hdr, 2, 3)
  $ht.Borders.Enable = 1
  Fill $ht @(@('Wytwórnia Przykładowa Sp. z o.o.', 'PROCEDURA', 'Nr: P-07'), @('Nadzór nad dokumentami', 'Wydanie: 3', 'Data: 2026-03-02'))
  $ht.Cell(1, 1).Merge($ht.Cell(2, 1))
  $ftr = $d.Sections.Item(1).Footers.Item(1).Range
  $ftr.Text = 'Strona '
  $ftr.Collapse(0)
  $d.Fields.Add($ftr, 33) | Out-Null   # PAGE

  P 'Nadzór nad dokumentami i zapisami' $sTitle
  P 'Procedura P-07, wydanie 3' $sSubtitle
  P 'Dokument przykładowy o wymyślonej treści, przygotowany do testów oprogramowania.'
  $sel.InsertBreak(7)   # podział strony

  P 'Spis treści'
  $d.TablesOfContents.Add($sel.Range, $true, 1, 3) | Out-Null
  ToEnd; NL
  $sel.InsertBreak(7)

  # numeracja nagłówków: szablon wielopoziomowy powiązany ze stylami nagłówków
  $lt = $script:word.ListGalleries.Item(3).ListTemplates.Item(5)
  Style $sH1
  $sel.Range.ListFormat.ApplyListTemplate($lt, $false, 0)
  T 'Cel i zakres'; NL
  P 'Procedura ustala sposób opracowania, zatwierdzania, wydawania i wycofywania dokumentów systemu zarządzania.'
  T 'Obowiązuje wszystkich pracowników wytwórni'
  $d.Footnotes.Add($sel.Range, $M, 'Z wyłączeniem praktykantów, których obowiązuje instrukcja I-02.') | Out-Null
  ToEnd
  T ' oraz podwykonawców wymienionych w rejestrze'
  $d.Endnotes.Add($sel.Range, $M, 'Rejestr podwykonawców prowadzi dział zakupów.') | Out-Null
  ToEnd; T '.'; NL

  P 'Definicje' $sH1
  P 'Dokument nadzorowany' $sH2
  P 'Dokument, którego każda kopia jest ewidencjonowana i wymieniana przy zmianie wydania.'
  P 'Zapis' $sH2
  P 'Dokument, w którym przedstawiono uzyskane wyniki lub dowody przeprowadzonych działań.'

  P 'Tryb postępowania' $sH1
  P 'Opracowanie' $sH2
  P 'Projekt dokumentu' $sH3
  P 'Autor przygotowuje projekt według wzoru. Kolejne kroki:'
  P 'pobranie aktualnego wzoru,' $sNumber
  P 'opracowanie treści:' $sNumber
  P 'część opisowa,' $sNumber2
  P 'załączniki:' $sNumber2
  P 'formularze,' $sNumber3
  P 'schematy,' $sNumber3
  P 'przekazanie do sprawdzenia.' $sNumber
  P 'Sprawdzenie' $sH3
  P 'Sprawdzający ocenia:'
  P 'zgodność z wymaganiami,' $sBullet
  P 'kompletność:' $sBullet
  P 'odwołania do innych dokumentów,' $sBullet2
  P 'numerację załączników,' $sBullet2
  P 'pozycje dodatkowe,' $sBullet3
  P 'czytelność.' $sBullet
  P 'Zatwierdzenie' $sH2
  T 'Dokument zatwierdza kierownik jednostki. Zakres opisano w rozdziale '
  $sel.InsertCrossReference(1, -1, 1, $true) | Out-Null   # nagłówek 1, tekst, hiperłącze
  T ' (rozdział '
  $sel.InsertCrossReference(1, -3, 1, $true) | Out-Null   # numer
  T '), a wzory są dostępne pod adresem '
  $d.Hyperlinks.Add($sel.Range, 'https://example.com/wzory?typ=procedura&wersja=3', $M, 'Wzory dokumentów', 'example.com/wzory') | Out-Null
  ToEnd; T '.'; NL

  P 'Odpowiedzialność' $sH1
  $t = Table 5 4
  Fill $t @(
    @('Czynność', 'Autor', 'Sprawdzający', 'Kierownik'),
    @('Opracowanie projektu', 'wykonuje', 'konsultuje', '—'),
    @('Sprawdzenie', 'poprawia', 'wykonuje', 'jest informowany'),
    @('Zatwierdzenie', '—', '—', 'wykonuje'),
    @('Wydanie i rozdzielnik', 'wykonuje', '—', 'nadzoruje'))
  $t.Rows.Item(1).HeadingFormat = $true
  $t.Rows.Item(1).Range.Font.Bold = $true
  AfterTable
  $sel.InsertCaption('Tabela', ' Podział odpowiedzialności', $M, 0) | Out-Null
  ToEnd; NL

  P 'Cytat z polityki jakości: „Każdy dokument ma właściciela”.' $sQuote
  T 'Tekst z wyróżnieniami: '
  $sel.Font.Bold = $true; T 'pogrubienie'; $sel.Font.Bold = $false; T ', '
  $sel.Font.Italic = $true; T 'kursywa'; $sel.Font.Italic = $false; T ', '
  $sel.Font.Underline = 1; T 'podkreślenie'; $sel.Font.Underline = 0; T ', '
  $sel.Font.StrikeThrough = $true; T 'przekreślenie'; $sel.Font.StrikeThrough = $false; T ', H'
  $sel.Font.Subscript = $true; T '2'; $sel.Font.Subscript = $false; T 'O, m'
  $sel.Font.Superscript = $true; T '3'; $sel.Font.Superscript = $false; T ', '
  $sel.Font.Name = 'Consolas'; T 'P-07/F-01'; $sel.Font.Name = $d.Styles.Item($sNormal).Font.Name; T ', '
  $sel.Range.HighlightColorIndex = 7; $sel.Font.Color = 255; T 'kolor czerwony'; $sel.Font.Color = -16777216
  T '.'; NL

  P 'Historia zmian' $sH1
  $t = Table 4 4
  Fill $t @(
    @('Wydanie', 'Data', 'Opis zmiany', 'Zatwierdził'),
    @('1', '2024-01-15', 'Pierwsze wydanie', 'A. Przykładowa'),
    @('2', '2025-06-30', 'Zmiana rozdzielnika; dodano rozdział 4', 'A. Przykładowa'),
    @('3', '2026-03-02', 'Aktualizacja definicji', 'J. Testowy'))
  $t.Rows.Item(1).HeadingFormat = $true
  AfterTable
  Save '01-procedure.docx'
}

# ---------------------------------------------------------------- 02 instrukcja robocza
function Build-02 {
  New-Doc
  $img1 = New-TestImage 'krok-1.png' 480 240 'Krok 1'
  $img2 = New-TestImage 'krok-2.jpg' 480 240 'Krok 2'
  P 'Pomiar przewodności wody oczyszczonej' $sTitle
  P 'Instrukcja robocza I-12' $sSubtitle

  # ostrzeżenie: tabela jednokomórkowa
  $t = Table 1 1
  $t.Cell(1, 1).Range.Text = 'UWAGA! Przed pomiarem sprawdź datę ważności wzorca.'
  $t.Cell(1, 1).Shading.BackgroundPatternColor = 0xCCFFFF
  AfterTable
  # ostrzeżenie: akapit cieniowany z ramką
  Style $sNormal
  $sel.ParagraphFormat.Shading.BackgroundPatternColor = 0xD9D9D9
  $sel.ParagraphFormat.Borders.Enable = 1
  T 'OSTRZEŻENIE: nie dotykaj elektrody palcami.'
  NL
  $sel.ParagraphFormat.Shading.BackgroundPatternColor = -16777216
  $sel.ParagraphFormat.Borders.Enable = 0

  P 'Przygotowanie' $sH1
  P 'Włącz konduktometr i odczekaj 15 minut.' $sNumber
  $sel.InlineShapes.AddPicture($img1, $false, $true) | Out-Null
  $d.InlineShapes.Item(1).AlternativeText = 'Konduktometr na stole laboratoryjnym'
  NL
  $sel.InsertCaption('Rysunek', ' Stanowisko pomiarowe', $M, 0) | Out-Null
  ToEnd; NL
  P 'Przepłucz elektrodę wodą oczyszczoną.' $sNumber
  $sel.InlineShapes.AddPicture($img2, $false, $true) | Out-Null
  NL
  P 'Zanurz elektrodę w próbce na głębokość 3 cm.' $sNumber
  Style $sNormal
  T 'Pierwszy wiersz akapitu'
  $sel.TypeText([string][char]11)   # podział wiersza w akapicie
  T "drugi wiersz po podziale`ttekst po tabulatorze."
  NL

  P 'Parametry' $sH1
  $t = Table 5 4
  Fill $t @(
    @('Parametr', 'Jednostka', 'Wartość', 'Tolerancja'),
    @('Przewodność', 'µS/cm', '≤ 1,3', '± 0,1'),
    @('Temperatura', '°C', '25', '± 0,5'),
    @('Objętość próbki', 'cm³', '100', '± 2'),
    @('Rezystywność', 'MΩ·cm', '≥ 0,77', '—'))
  $t.Rows.Item(1).HeadingFormat = $true
  $t.Rows.Item(1).Shading.BackgroundPatternColor = 0xE0E0E0
  $t.Columns.Item(3).Select()
  $script:word.Selection.ParagraphFormat.Alignment = 2   # do prawej
  AfterTable
  P 'Wynik zapisz w formularzu F-12/01. Symbol: Ω, znak stopnia: 20 °C, ułamek: ½, strzałka: →.'
  Save '02-work-instruction.docx'
}

# ---------------------------------------------------------------- 03 formularz
function Build-03 {
  New-Doc
  P 'Karta przeglądu urządzenia' $sTitle
  # znaczniki [[…]] dzielone na przebiegi zmianą formatowania w środku
  Style $sNormal
  T 'Nazwa urządzenia: [[Nazwa urzą'
  $sel.Font.Bold = $true; T 'dzenia | te'; $sel.Font.Bold = $false; T 'xt | wymagane]]'; NL
  T 'Data przeglądu: [['
  $sel.Font.Italic = $true; T 'Data'; $sel.Font.Italic = $false
  T ' | date | wyma'
  $sel.Font.Color = 255; T 'gane'; $sel.Font.Color = -16777216; T ']]'; NL

  $t = Table 7 5
  Fill $t @(
    @('Lp.', 'Czynność', 'Wynik', $null, 'Uwagi'),
    @($null, $null, 'zgodny', 'niezgodny', $null),
    @('1', 'Oględziny zewnętrzne', '', '', ''),
    @('2', 'Sprawdzenie zabezpieczeń', '', '', ''),
    @('3', 'Próba działania', '', '', ''),
    @('[[#each pozycje]]', '[[Czynność | text]]', '[[Zgodny | checkbox]]', '[[Niezgodny | checkbox]]', '[[Uwagi | textarea]]'),
    @('Podsumowanie', $null, $null, $null, $null))
  # kontrolki pól wyboru w wierszach 3–5
  for ($r = 3; $r -le 5; $r++) {
    foreach ($c in 3, 4) {
      $cc = $d.ContentControls.Add(8, $t.Cell($r, $c).Range)
      $cc.Title = "Wynik $($r - 2) kol $c"; $cc.Tag = "wynik_$($r - 2)_$c"
      if ($r -eq 3 -and $c -eq 3) { $cc.Checked = $true }
    }
  }
  $t.Rows.Item(1).HeadingFormat = $true
  # scalenia: poziome w wierszu 1 (Wynik), pionowe w kolumnach 1, 2, 5; ostatni wiersz cały
  $t.Cell(1, 5).Merge($t.Cell(2, 5))
  $t.Cell(1, 2).Merge($t.Cell(2, 2))
  $t.Cell(1, 1).Merge($t.Cell(2, 1))
  $t.Cell(1, 3).Merge($t.Cell(1, 4))
  $t.Cell(7, 1).Merge($t.Cell(7, 5))
  AfterTable

  NL
  T 'Ocena końcowa: '; NL
  $cc = CCAt 4   # lista rozwijana
  $cc.Title = 'Ocena'; $cc.Tag = 'ocena'
  $cc.DropdownListEntries.Add('dopuszczone', 'ok') | Out-Null
  $cc.DropdownListEntries.Add('dopuszczone warunkowo', 'warunkowo') | Out-Null
  $cc.DropdownListEntries.Add('wycofane z użytku', 'wycofane') | Out-Null
  $cc.DropdownListEntries.Item(2).Select()
  T 'Rodzaj przeglądu: '; NL
  $cc = CCAt 3   # pole kombi
  $cc.Title = 'Rodzaj'; $cc.Tag = 'rodzaj'
  $cc.DropdownListEntries.Add('okresowy', 'okresowy') | Out-Null
  $cc.DropdownListEntries.Add('po naprawie', 'naprawa') | Out-Null
  T 'Następny przegląd: '; NL
  $cc = CCAt 6   # data
  $cc.Title = 'Następny przegląd'; $cc.Tag = 'nastepny'
  $cc.DateDisplayFormat = 'yyyy-MM-dd'
  $cc.Range.Text = '2027-03-02'
  T 'Wykonał: '; NL
  $cc = CCAt 1   # zwykły tekst
  $cc.Title = 'Wykonał'; $cc.Tag = 'wykonal'
  $cc.Range.Text = 'Jan Testowy'
  T 'Zatwierdził (puste pole): '; NL
  $cc = CCAt 1
  $cc.Title = 'Zatwierdził'; $cc.Tag = 'zatwierdzil'
  P 'Uwagi dodatkowe:'; NL
  $cc = CCAt 0   # tekst sformatowany, blokowy
  $cc.Title = 'Uwagi'; $cc.Tag = 'uwagi'
  $cc.Range.Text = 'Wymieniono uszczelkę. Urządzenie sprawne.'
  # pola formularza starszego typu
  T 'Pole starszego typu: '
  $ff = $d.FormFields.Add($sel.Range, 70)   # pole tekstowe
  $ff.Name = 'PoleTekstowe'; $ff.Result = 'wartość'
  ToEnd; T ' zaznaczenie: '
  $ff = $d.FormFields.Add($sel.Range, 71)   # pole wyboru
  $ff.Name = 'PoleWyboru'; $ff.CheckBox.Value = $true
  ToEnd; NL
  P 'Podpis: ........................................    Data: ....................'
  Save '03-form.docx'
}

# ---------------------------------------------------------------- 04 zmiany śledzone i komentarze
function Build-04 {
  New-Doc
  Set-Author 'Anna Przykładowa' 'AP'
  P 'Instrukcja przyjmowania dostaw' $sTitle
  P 'Dostawy przyjmuje magazynier w godzinach 7:00–15:00.'
  P 'Każdą dostawę porównuje się z zamówieniem i dokumentem przewozowym.'
  P 'Towar uszkodzony odkłada się do strefy kwarantanny.'
  P 'Sprawdź opakowania.' $sNumber
  P 'Policz sztuki.' $sNumber
  P 'Podpisz dokument przewozowy.' $sNumber
  $t = Table 3 3
  Fill $t @(@('Towar', 'Ilość', 'Stan'), @('Uszczelki', '200', 'dobry'), @('Filtry', '40', 'dobry'))
  AfterTable
  P 'Akapit do usunięcia w całości.'
  P 'Akapit końcowy.'

  $d.TrackRevisions = $true
  # wstawienie i usunięcie w tekście (autor 1)
  $r = $d.Paragraphs.Item(2).Range
  $f = $r.Find
  if ($f.Execute('7:00–15:00')) { $r.Text = '6:00–14:00' }
  $r = $d.Paragraphs.Item(3).Range; $r.MoveEnd(1, -1) | Out-Null; $r.InsertAfter(' Niezgodności zapisuje się w protokole.')
  $d.Comments.Add($d.Paragraphs.Item(3).Range, 'Czy protokół ma wzór? Proszę wskazać numer formularza.') | Out-Null

  Set-Author 'Jan Testowy' 'JT'
  # zmiana formatowania (autor 2)
  $r = $d.Paragraphs.Item(4).Range
  if ($r.Find.Execute('kwarantanny')) { $r.Font.Bold = $true }
  # usunięcie całego akapitu
  $n = $d.Paragraphs.Count
  $d.Paragraphs.Item($n - 2).Range.Delete() | Out-Null
  # nowy akapit i nowy punkt listy
  $d.Paragraphs.Item(6).Range.InsertParagraphAfter()
  $d.Paragraphs.Item(7).Range.InsertBefore('Sprawdź numer partii.')
  # zmiana w komórce i nowy wiersz tabeli
  $tb = $d.Tables.Item(1)
  $tb.Cell(2, 2).Range.Text = '250'
  $tb.Rows.Add() | Out-Null
  $tb.Cell(4, 1).Range.Text = 'Zawory'
  $tb.Cell(4, 2).Range.Text = '12'
  $tb.Cell(4, 3).Range.Text = 'do kontroli'
  $tb.Rows.Item(3).Delete()
  # przeniesienie akapitu (wytnij i wklej)
  $c = $d.Comments.Add($d.Paragraphs.Item(1).Range, 'Tytuł do uzgodnienia z działem jakości.')
  $d.TrackRevisions = $false
  Set-Author 'Anna Przykładowa' 'AP'
  $c.Replies.Add($c.Scope, 'Uzgodnione, zostaje.') | Out-Null
  try { $d.Comments.Item(1).Done = $true } catch {}
  Save '04-tracked-changes.docx'
  Set-Author 'Autor Testowy' 'AT'
}

# ---------------------------------------------------------------- 05 polskie znaki
function Build-05 {
  New-Doc
  $img = New-TestImage 'zdjęcie żółtej gęśli.png' 300 150 'ąćęłńóśźż'
  $st = $d.Styles.Add('Ważna uwaga — żółć', 1)   # styl akapitu
  $st.BaseStyle = $d.Styles.Item($sNormal)
  $st.Font.Bold = $true
  $cs = $d.Styles.Add('Wyróżnienie źródła', 2)   # styl znaku
  $cs.Font.Italic = $true
  $hs = $d.Styles.Add('Nagłówek własny łączący', 1)
  $hs.BaseStyle = $d.Styles.Item($sH2)

  P 'Zażółć gęślą jaźń — ZAŻÓŁĆ GĘŚLĄ JAŹŃ' $sTitle
  P 'Pchnąć w tę łódź jeża lub ośm skrzyń fig.'
  Style $sNormal
  $sel.Style = $st
  T 'Akapit w stylu o polskiej nazwie.'; NL
  $sel.Style = $hs
  T 'Nagłówek w stylu pochodnym od Nagłówka 2'; NL
  Style $sNormal
  T 'Zwykły tekst, a potem '
  $sel.Style = $cs; T 'znaki w stylu znakowym'; $sel.Font.Reset(); Style $sNormal
  T ' i znowu zwykły.'; NL

  T 'Znaki niełamiące: 10'
  $sel.TypeText([string][char]0x00A0); T 'kg, art.'; $sel.TypeText([string][char]0x00A0); T '5, biało'
  $sel.TypeText([string][char]0x2011); T 'czerwony, prze'
  $sel.TypeText([string][char]0x00AD); T 'niesienie, wąska spacja 5'
  $sel.TypeText([string][char]0x202F); T '%.'; NL
  P 'Ligatury zapisane znakami: ﬁlm, ﬂota, oﬃce; cudzysłowy „polskie” i »francuskie«; myślnik — półpauza – wielokropek…'
  P 'Inne pisma: Ελληνικά, Кирилиця, 日本語, עברית, emoji 🙂 i znak spoza BMP 𝔘.'
  $sel.InsertSymbol(-3844, 'Wingdings', $true)   # znak z czcionki symbolowej
  T ' znak z czcionki Wingdings.'; NL

  T 'Tekst z zakładką o polskiej nazwie.'
  $r = $d.Paragraphs.Item($d.Paragraphs.Count).Range
  $d.Bookmarks.Add('Zakładka_żółć_ąę', $r) | Out-Null
  NL
  T 'Odsyłacz do zakładki: '
  $d.Hyperlinks.Add($sel.Range, '', 'Zakładka_żółć_ąę', $M, 'przejdź do zakładki') | Out-Null
  ToEnd; NL
  T 'Adres z polskimi znakami: '
  $d.Hyperlinks.Add($sel.Range, 'https://example.com/zażółć/gęślą?jaźń=tak', $M, $M, 'example.com/zażółć') | Out-Null
  ToEnd; NL
  $sel.InlineShapes.AddPicture($img, $false, $true) | Out-Null
  $d.InlineShapes.Item(1).AlternativeText = 'Zdjęcie żółtej gęśli'
  $d.InlineShapes.Item(1).Title = 'Tytuł obrazu: łąka'
  NL
  $t = Table 2 2
  Fill $t @(@('Źródło', 'Ścieżka'), @('Łódź', 'ul. Żółkiewskiego 5/7'))
  AfterTable
  Set-DocProp 'Title' 'Zażółć gęślą jaźń'
  Set-DocProp 'Subject' 'Polskie znaki wszędzie'
  Set-DocProp 'Keywords' 'żółć; gęśl; jaźń'
  Add-CustomProp 'Właściciel' 'Dział Jakości'
  Save '05-polish-names.docx'
}

# ---------------------------------------------------------------- 06 dokument trudny
function Step([string]$what, [scriptblock]$body) {
  try { & $body; $script:log += "  ${what}: ok" }
  catch { $script:log += "  ${what}: POMINIĘTE ($($_.Exception.Message -replace '\s+', ' '))"; ToEnd }
}
function Build-06([string]$name, [int]$format, [bool]$macro) {
  New-Doc
  P 'Dokument trudny' $sTitle
  P 'Tabela zagnieżdżona' $sH1
  $t = Table 2 2
  Fill $t @(@('Komórka zewnętrzna A1', 'B1'), @('A2', ''))
  $inner = $d.Tables.Add($t.Cell(2, 2).Range, 2, 2)
  $inner.Borders.Enable = 1
  $inner.Cell(1, 1).Range.Text = 'wewnętrzna 1'
  $inner.Cell(1, 2).Range.Text = 'wewnętrzna 2'
  $inner.Cell(2, 1).Range.Text = 'wewnętrzna 3'
  $deep = $d.Tables.Add($inner.Cell(2, 2).Range, 1, 1)
  $deep.Borders.Enable = 1
  $deep.Cell(1, 1).Range.Text = 'trzeci poziom'
  AfterTable

  P 'Pole tekstowe' $sH1
  Step 'pole tekstowe' {
    $tb = $d.Shapes.AddTextbox(1, 100, 100, 220, 60, $sel.Range)
    $tb.TextFrame.TextRange.Text = 'Tekst w polu tekstowym, poza głównym tokiem dokumentu.'
    $tb.WrapFormat.Type = 4
  }
  P 'Akapit, do którego zakotwiczono pole tekstowe.'

  P 'Równanie' $sH1
  Step 'równanie' {
    $r = $sel.Range
    $r.Text = 'x=(-b±√(b^2-4ac))/2a'
    $om = $d.OMaths.Add($r)
    $d.OMaths.Item(1).BuildUp()
    ToEnd; NL
  }
  P 'Równanie w wierszu tekstu powyżej.'

  P 'Kształt i grafika WordArt' $sH1
  Step 'kształt' {
    $sh = $d.Shapes.AddShape(1, 80, 80, 120, 40, $sel.Range)
    $sh.TextFrame.TextRange.Text = 'Prostokąt'
    $sh.AlternativeText = 'Prostokąt z napisem'
  }
  P 'Akapit z kształtem.'

  P 'SmartArt' $sH1
  Step 'SmartArt' {
    $sa = $d.Shapes.AddSmartArt($script:word.SmartArtLayouts.Item(1), 80, 80, 300, 150, $sel.Range)
    $sa.SmartArt.AllNodes.Item(1).TextFrame2.TextRange.Text = 'Planuj'
    $sa.SmartArt.AllNodes.Item(2).TextFrame2.TextRange.Text = 'Wykonaj'
    $sa.SmartArt.AllNodes.Item(3).TextFrame2.TextRange.Text = 'Sprawdź'
    $sa.ConvertToInlineShape() | Out-Null
  }
  ToEnd; NL

  P 'Pola' $sH1
  T 'Data utworzenia: '; $d.Fields.Add($sel.Range, 21, '\@ "yyyy-MM-dd"') | Out-Null; ToEnd; NL   # CREATEDATE
  T 'Liczba stron: '; $d.Fields.Add($sel.Range, 26) | Out-Null; ToEnd; NL                          # NUMPAGES
  T 'Pole z błędem: '; $d.Fields.Add($sel.Range, -1, 'REF NieMaTakiejZakladki') | Out-Null; ToEnd; NL
  T 'Symbol przez pole: '; $d.Fields.Add($sel.Range, -1, 'SYMBOL 937 \u') | Out-Null; ToEnd; NL

  P 'Sekcje i kolumny' $sH1
  P 'Tekst przed podziałem sekcji.'
  $sel.InsertBreak(3)   # sekcja ciągła
  $d.Sections.Item($d.Sections.Count).PageSetup.TextColumns.SetCount(2)
  P 'Tekst w dwóch kolumnach. Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor.'
  $sel.InsertBreak(8)   # podział kolumny
  P 'Druga kolumna.'
  $sel.InsertBreak(2)   # nowa strona i sekcja
  $sec = $d.Sections.Item($d.Sections.Count)
  $sec.PageSetup.TextColumns.SetCount(1)
  $sec.PageSetup.Orientation = 1
  P 'Sekcja pozioma.'

  P 'Ramka, inicjał i tekst ukryty' $sH1
  T 'Tekst widoczny, '
  $sel.Font.Hidden = $true; T 'tekst ukryty, '; $sel.Font.Hidden = $false
  T 'znowu widoczny. '
  $sel.Font.SmallCaps = $true; T 'Kapitaliki'; $sel.Font.SmallCaps = $false
  T ' i '
  $sel.Font.AllCaps = $true; T 'wersaliki z atrybutu'; $sel.Font.AllCaps = $false
  T '.'; NL
  Step 'inicjał' {
    T 'Akapit z inicjałem wpuszczonym na trzy wiersze, żeby sprawdzić ramkę tekstu w akapicie.'
    $sel.Paragraphs.Item(1).DropCap.Position = 1
    ToEnd; NL
  }
  Step 'linia pozioma' { $sel.InlineShapes.AddHorizontalLineStandard() | Out-Null; ToEnd; NL }
  Step 'znak wodny w nagłówku' {
    $wm = $d.Sections.Item(1).Headers.Item(1).Shapes.AddTextEffect(0, 'PROJEKT', 'Arial', 48, $false, $false, 0, 0)
    $wm.Name = 'ZnakWodny'
  }
  if ($macro) {
    Step 'makro' {
      $mod = $d.VBProject.VBComponents.Add(1)
      $mod.CodeModule.AddFromString("Sub Przyklad()`r`n  MsgBox ""makro testowe""`r`nEnd Sub")
    }
  }
  P 'Koniec dokumentu.'
  Save $name $format
}

# ---------------------------------------------------------------- 08 wykres
# Osobno, bo wykres uruchamia Excela.
function Build-08 {
  New-Doc
  P 'Obiekty osadzone' $sTitle
  P 'Wykres' $sH1
  Step 'wykres' {
    $ch = $sel.InlineShapes.AddChart2(-1, 51, $sel.Range)
    $ch.Chart.ChartData.Workbook.Close()
  }
  ToEnd; NL

  # Osadzony arkusz (InlineShapes.AddOLEObject 'Excel.Sheet.12') wywraca Worda 16.0.20625 przy automatyzacji:
  # do dodania ręcznie, gdy będzie potrzebny.
  P 'Koniec dokumentu.'
  Save '08-embedded.docx'
}

$builders = [ordered]@{
  '01' = { Build-01 }
  '02' = { Build-02 }
  '03' = { Build-03 }
  '04' = { Build-04 }
  '05' = { Build-05 }
  '06' = { Build-06 '06-hard.docx' 16 $false }
  '07' = { Build-06 '07-hard-macro.docm' 13 $true }
  '08' = { Build-08 }
}

foreach ($k in $builders.Keys) {
  if ($Only -and $k -ne $Only) { continue }
  Start-Word
  try {
    & $builders[$k]
    $script:log += "${k}: ok"
  } catch {
    $script:log += "${k}: BŁĄD w wierszu $($_.InvocationInfo.ScriptLineNumber): $($_.Exception.Message -replace '\s+', ' ')"
    if ($script:d) { try { $script:d.Close([ref]0) } catch {} ; $script:d = $null }
  }
  Stop-Word
}
$script:log | Set-Content -Encoding UTF8 ([System.IO.Path]::Combine($outDir, 'build.log'))
$script:log
