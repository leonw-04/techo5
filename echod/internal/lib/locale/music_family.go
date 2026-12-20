package locale

// MusicFamilyText follows the screen language, with English fallback, like Text.
func MusicFamilyText(lang, key string) string {
	words := map[string][2]string{
		"testing":        {"Testing access…", "Zugang wird geprüft…"},
		"tested":         {"Access confirmed. This profile can use the player. No settings were changed.", "Zugang bestätigt. Dieses Profil kann den Player nutzen. Keine Einstellungen wurden geändert."},
		"test_failed":    {"Access test failed. Check the connection and try again.", "Zugangstest fehlgeschlagen. Verbindung prüfen und erneut versuchen."},
		"intro":          {"Each person uses their own Music Assistant access token. All profiles share the same server and player.", "Jede Person verwendet ihr eigenes Music-Assistant-Zugangstoken. Alle Profile teilen sich denselben Server und Player."},
		"server":         {"Server address", "Serveradresse"},
		"shared":         {"This address applies to all profiles. To change it later, remove the existing profiles first.", "Diese Adresse gilt für alle Profile. Zum späteren Ändern müssen die vorhandenen Profile zuerst entfernt werden."},
		"server_changed": {"The server address has changed. Reopen setup before testing.", "Die Serveradresse hat sich geändert. Bitte die Einrichtung vor dem Test erneut öffnen."},
		"opening":        {"Profile selection", "Profilauswahl"},
		"default_note":   {"Only used when remembering profiles is enabled and no last profile exists.", "Wird nur beim Merken von Profilen verwendet, wenn kein zuletzt gewähltes Profil vorhanden ist."},
		"device":         {"Playback and device pairing", "Wiedergabe und Gerätekopplung"},
		"discovery":      {"Music Assistant must know this device as a Sendspin player. If manual discovery is needed, enter one of these addresses in the Sendspin settings in Music Assistant: %s", "Music Assistant muss dieses Gerät als Sendspin-Player kennen. Falls die manuelle Erkennung nötig ist, trage eine dieser Adressen in den Sendspin-Einstellungen von Music Assistant ein: %s"},
		"empty":          {"No profiles configured", "Noch keine Profile"},
		"one":            {"1 profile", "1 Profil"},
		"count":          {"%d profiles", "%d Profile"},
		"token":          {"Access token (long-lived)", "Zugangstoken (langlebig)"},
		"save":           {"Save profile", "Profil speichern"},
		"color_":         {"Automatic", "Automatisch"},
		"color_blue":     {"Blue", "Blau"},
		"color_green":    {"Green", "Grün"},
		"color_purple":   {"Purple", "Violett"},
		"color_orange":   {"Orange", "Orange"},
		"color_pink":     {"Pink", "Rosa"},
		"profiles":       {"Profiles", "Profile"},
		"choose":         {"Select profile", "Profil auswählen"},
		"switch":         {"Switch profile", "Profil wechseln"},
		"new":            {"Add profile", "Profil hinzufügen"},
		"name":           {"Display name", "Anzeigename"},
		"color":          {"Avatar color", "Avatar-Farbe"},
		"default":        {"Start profile (optional)", "Startprofil (optional)"},
		"ask":            {"Ask on every library opening", "Bei jedem Öffnen der Bibliothek fragen"},
		"remember":       {"Remember the last selected profile", "Zuletzt ausgewähltes Profil merken"},
		"active":         {"Active", "Aktiv"},
		"test":           {"Test access", "Zugang testen"},
		"delete":         {"Delete profile", "Profil löschen"},
		"confirm":        {"Confirm deletion", "Löschen bestätigen"},
		"none":           {"No profile selected", "Kein Profil ausgewählt"},
		"setup":          {"Add profiles in the protected setup page.", "Profile auf der geschützten Einrichtungsseite hinzufügen."},
		"failed":         {"Could not save profile settings. Check the name, token and server.", "Profileinstellungen konnten nicht gespeichert werden. Name, Token und Server prüfen."},
		"auth":           {"Access token rejected. Check it in Music Assistant and TECHO5 setup.", "Zugangstoken abgelehnt. Bitte in Music Assistant und TECHO5 prüfen."},
		"forbidden":      {"Music Assistant does not allow this action for this user.", "Music Assistant erlaubt diese Aktion für diesen Benutzer nicht."},
		"offline":        {"Music Assistant is not reachable.", "Music Assistant ist nicht erreichbar."},
		"no_player":      {"This profile cannot access the Echo Show player.", "Dieses Profil hat keinen Zugriff auf den Echo-Show-Player."},
		"error":          {"Music Assistant could not complete the request.", "Music Assistant konnte die Anfrage nicht ausführen."},
		"changed":        {"The profile changed. Choose a profile again.", "Das Profil wurde geändert. Bitte erneut auswählen."},
	}
	w := words[key]
	if lang == "de" {
		return w[1]
	}
	return w[0]
}
