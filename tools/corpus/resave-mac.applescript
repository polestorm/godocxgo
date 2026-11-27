-- Otwiera każdy dokument z katalogu wejściowego w Wordzie dla macOS i zapisuje go ponownie do katalogu wyjściowego.
-- Oba katalogi muszą leżeć w kontenerze Worda (~/Library/Group Containers/UBF8T346G9.Office/), inaczej piaskownica
-- pyta o dostęp do każdego pliku. Uruchamia to resave-mac.sh.
on run argv
	set inDir to item 1 of argv
	set outDir to item 2 of argv
	set names to paragraphs of (do shell script "ls " & quoted form of inDir)
	tell application "Microsoft Word"
		set oldName to user name
		set oldInitials to user initials
		set user name to "Autor Testowy"
		set user initials to "AT"
		set done to {}
		try
			repeat with n in names
				set nm to n as text
				set dst to my hfsPath(outDir & "/" & nm)
				open (my posixFile(inDir & "/" & nm))
				delay 2
				set d to document 1
				-- Word zalogowany na konto podpisuje plik nazwą konta mimo „user name”: usuwamy dane osobiste przy zapisie
				-- (autorzy zmian śledzonych i komentarzy stają się wtedy anonimowi).
				set remove personal information of d to true
				if nm ends with ".docm" then
					save as d file name dst file format format documentME
				else
					save as d file name dst file format format document
				end if
				close document 1 saving no
				set end of done to nm
			end repeat
		on error msg
			set user name to oldName
			set user initials to oldInitials
			error msg
		end try
		set user name to oldName
		set user initials to oldInitials
		return (version as text) & ": " & (count of done)
	end tell
end run

on hfsPath(p)
	return (POSIX file p) as text
end hfsPath

on posixFile(p)
	return POSIX file p
end posixFile
