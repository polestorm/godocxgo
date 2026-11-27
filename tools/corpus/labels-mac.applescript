-- Otwiera każdy dokument .docx z katalogu w Wordzie dla macOS i zapisuje obok plik <nazwa>.labels.txt: dla każdego
-- akapitu wiersz „etykieta<TAB>tekst”, gdzie etykieta to numer albo punktor, który pokazuje Word (pusta dla akapitu
-- bez numeracji). Dokumentów nie zmienia; pliki blokady Worda (~$…) pomija. Katalog musi leżeć w kontenerze Worda; uruchamia to labels-mac.sh.
on run argv
	set dir to item 1 of argv
	set names to paragraphs of (do shell script "ls " & quoted form of dir & " | grep '\\.docx$' | grep -v '^~'")
	tell application "Microsoft Word"
		repeat with n in names
			set nm to n as text
			open (POSIX file (dir & "/" & nm))
			delay 1
			set d to document 1
			set out to ""
			repeat with i from 1 to (count of paragraphs of d)
				set r to text object of paragraph i of d
				set body to content of r
				if body ends with return then
					if (count of body) > 1 then
						set body to text 1 thru -2 of body
					else
						set body to ""
					end if
				end if
				set out to out & (list string of list format of r) & tab & body & linefeed
			end repeat
			set f to open for access (POSIX file (dir & "/" & (text 1 thru -6 of nm) & ".labels.txt")) with write permission
			set eof of f to 0
			write out to f as «class utf8»
			close access f
			close d saving no
		end repeat
		return (version as text)
	end tell
end run
