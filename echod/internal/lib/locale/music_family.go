package locale

// MusicFamilyText follows the screen language, with English fallback, like Text.
func MusicFamilyText(lang, key string) string {
	words := map[string][2]string{
		"profiles":  {"Family profiles", "Familienprofile"},
		"choose":    {"Who wants to listen to music?", "Wer möchte Musik hören?"},
		"switch":    {"Switch profile", "Profil wechseln"},
		"new":       {"Add profile", "Profil hinzufügen"},
		"name":      {"Display name", "Anzeigename"},
		"color":     {"Avatar color", "Avatar-Farbe"},
		"default":   {"Preferred profile", "Standardprofil"},
		"ask":       {"Ask on every library opening", "Bei jedem Öffnen der Bibliothek fragen"},
		"remember":  {"Remember the last selected profile", "Zuletzt ausgewähltes Profil merken"},
		"active":    {"Active", "Aktiv"},
		"test":      {"Test access", "Zugang testen"},
		"delete":    {"Delete profile", "Profil löschen"},
		"confirm":   {"Confirm deletion", "Löschen bestätigen"},
		"none":      {"No profile selected", "Kein Profil ausgewählt"},
		"setup":     {"Add profiles in the protected setup page.", "Profile auf der geschützten Einrichtungsseite hinzufügen."},
		"failed":    {"Could not save profile settings. Check the name, token and server.", "Profileinstellungen konnten nicht gespeichert werden. Name, Token und Server prüfen."},
		"auth":      {"Access token rejected. Check it in Music Assistant and TECHO5 setup.", "Zugangstoken abgelehnt. Bitte in Music Assistant und TECHO5 prüfen."},
		"forbidden": {"Music Assistant does not allow this action for this user.", "Music Assistant erlaubt diese Aktion für diesen Benutzer nicht."},
		"offline":   {"Music Assistant is not reachable.", "Music Assistant ist nicht erreichbar."},
		"no_player": {"This profile cannot access the Echo Show player.", "Dieses Profil hat keinen Zugriff auf den Echo-Show-Player."},
		"error":     {"Music Assistant could not complete the request.", "Music Assistant konnte die Anfrage nicht ausführen."},
		"changed":   {"The profile changed. Choose a profile again.", "Das Profil wurde geändert. Bitte erneut auswählen."},
	}
	w := words[key]
	if lang == "de" {
		return w[1]
	}
	return w[0]
}
