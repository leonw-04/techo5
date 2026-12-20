# Music Assistant – Benutzerprofile (experimentell)

## Architektur

TECHO5 besitzt bereits eine native Musikbibliothek (Künstler, Alben, Titel, Playlists,
Radio, Suche, Favoriten, zuletzt gehört, Quellen/Ordner, Podcasts, Hörbücher und Queue)
unter `echod/internal/feature/display/library_*.go`. Sie nutzt die HTTP-API aus
`echod/internal/lib/musicassistant`. Die Now-Playing-Seite zeigt die Informationen
des vorhandenen Players. Die neue Profilwahl erweitert diese nativen Seiten; sie
bettet keine fremde Weboberfläche ein.

Die Audioverbindung und die Sendspin-Identität sind unverändert. Es wird kein
zusätzlicher virtueller Lautsprecher erzeugt. Die Musikbibliothek im Profilmodus
spielt ausschließlich auf dem vorhandenen Gerät, identifiziert über die
Sendspin-Schlüssel-ID bzw. die MAC. Music Assistant entscheidet, welche Musikquellen,
Player und Operationen der angemeldete Benutzer verwenden darf. Bei einem Fehler
nutzt die Profilbibliothek nicht die Home-Assistant-Service-Identität als Ersatz.

## Einrichtung

1. Verwende eine Music-Assistant-Version mit Benutzerverwaltung und HTTP-API
   (die bestehende Bibliothek dieses Forks verwendet bereits API-Funktionen der
   Versionen 2.10/2.11). Die zu deiner Version gehörende API-Referenz ist unter
   `http://MA-SERVER:8095/api-docs` verfügbar.
2. In Music Assistant unter **Einstellungen → Benutzerverwaltung** für jedes
   Person einen eigenen Benutzer erstellen. Rolle „User“ oder eine
   entsprechend eingeschränkte eigene Rolle vergeben. Den Echo Show in den erlaubten
   Playern freigeben. Ein Gast darf standardmäßig nicht wiedergeben oder die
   Warteschlange bearbeiten. Für normale Wiedergabe keine Administrator-Tokens verwenden.
3. In der Music-Assistant-Oberfläche als jeweiliger Benutzer anmelden. Unter
   **Einstellungen → Profil → Sicherheit** ein langlebiges Access-Token erstellen.
   Musikquellen mit den passenden Eigentümer- und Freigabeeinstellungen versehen.
   Quelle und Playlists werden von Music Assistant verwaltet, nicht in TECHO5 kopiert.
4. TECHO5s vorhandene geschützte Setup-Seite öffnen. Unter **Sound → Music Assistant → Profile**
   im geöffneten Formular **Profil hinzufügen** die gemeinsame Serveradresse,
   Anzeigenamen, Zugangstoken und optional Avatar-Farbe der ersten Person angeben.
   Möglichst HTTPS mit einem vertrauenswürdigen Zertifikat verwenden.
   „Profil speichern“ speichert Adresse und Profil gemeinsam. Es gibt keinen
   separaten Hauptaccount.
5. Alle weiteren Personen über **Profil hinzufügen** mit ihren eigenen Tokens
   einrichten. Die Serveradresse gilt für alle. „Zugang testen“ prüft auch
   vor dem Speichern, ob das Profil den vorhandenen Player erreichen darf.
   Die Eingaben bleiben beim Test im Browser erhalten, sofern JavaScript aktiv
   ist. Ein leeres Tokenfeld beim Bearbeiten behält den vorhandenen Token.
   Löschen erfordert Bestätigung. Unter **Wiedergabe und Gerätekopplung**
   lässt sich Sendspin wie bisher einmalig verbinden und die Verzögerung einstellen.
6. Unter **Profilauswahl** einstellen, ob jedes Mal gefragt oder das letzte
   Profil gemerkt werden soll. Das optionale Startprofil ist nur eine
   Komforteinstellung für den Fall, dass kein letztes Profil existiert.
   Kein neu angelegtes Profil ist automatisch ausgewählt oder bevorzugt.
7. Auf dem Echo Show die Musikbibliothek über das vorhandene Dashboard bzw. den
   Bibliotheksknopf in Now Playing öffnen. Die Auswahl „Profil auswählen“
   erscheint. Weitere Personen sind über die Seitentasten erreichbar.
   Der Kopf der Bibliothek zeigt das aktive Profil und öffnet die Auswahl erneut.
   Die Startseite zeigt zuletzt gespielte Titel und Favoriten mit großen Albumcovern; das Haus-Symbol führt wieder dorthin. Die bisherigen Bibliothekstabs und Such-Tastatur bleiben erhalten.

Die Auswahl eines anderen Profils verändert nicht den Audiostream und sendet
keinen Stopp-/Play-Befehl. Neu ausgelöste Bibliotheksaktionen verwenden dessen
Token. Bereits vom Server angenommene Aktionen können nach einem Wechsel noch
wirksam werden. Es gibt eine gemeinsame physische Wiedergabe/Warteschlange.

## Sicherheit und Migration

* Profile und Auswahl befinden sich in der vorhandenen atomar geschriebenen
  Konfigurationsdatei (Modus 0600). Das bisherige Token wird beim Laden als
  Profil „Music Assistant“ übernommen; die nächste Speicherung persistiert die Migration.
  Der bisherige Token-Slot spiegelt für bestehende Daemon-Aufrufer nur das aktive
  Profil. Ein aktives Profil zu löschen leert diesen Slot; neu auswählen.
* Kein Token wird in den Profilfeldern zurückgegeben; die Tokenfelder sind leer.
  Die vorhandene Session-, POST- und CSRF-Prüfung der Setup-Seite bleibt aktiv.
  Einstellungsdateiexport blendet alle Profil-Token aus; lokale Diagnosebereinigung
  kennt die Profil-Token. Ein Restore übernimmt passende lokale Tokens nur für
  dieselbe Serveradresse und interne ID, niemals fremde importierte Tokens.
* Die Serveradresse kann mit gespeicherten Profilen nicht einfach
  gewechselt werden. Erst alte Profile entfernen und für den neuen Server neue
  Tokens ausstellen. HTTP-Redirects der API werden nicht verfolgt.
* Profilwahl ist keine PIN-Anmeldung: Jede Person am Touchscreen kann ein
  konfiguriertes Profil auswählen. Das ist eine Komfortfunktion, keine Zugriffssperre am Gerät.
  Die Rollen und Freigaben müssen in Music Assistant korrekt eingestellt sein.
  Home Assistant bleibt für seine eigenen Dashboards und Automationen unabhängig;
  diese haben ihre eigenen Berechtigungen.
* HTTP ist nur für ein entsprechend vertrauenswürdiges lokales Netzwerk geeignet;
  es verschlüsselt Tokens nicht auf dem Transportweg. Das vorhandene
  TECHO5-Konfigurationsmodell schützt die Datei durch Unix-Dateirechte und
  verschlüsselt die Tokens nicht zusätzlich.

## Fehlerbehebung

- **Token abgelehnt:** Benutzer in Music Assistant prüfen, neuen Token erstellen
  und im Profil speichern. Das Profil anschließend erneut öffnen.
- **Kein Player:** Den vorhandenen Sendspin-Player in Music Assistant verbinden
  und dem betreffenden Benutzer die Player-Freigabe erteilen.
- **Server nicht erreichbar:** URL, Netzwerk, DNS und Zertifikat prüfen.
- **Aktion verboten:** Keine Berechtigungsausweitung vornehmen, sofern nicht
  beabsichtigt; eine geeignete Music-Assistant-Rolle einstellen.
- **Andere Musikquellen:** In Music Assistant die Eigentümer und Freigaben der
  Musikquellen prüfen.

## Bauen und auf einem bereits laufenden Echo Show 8 testen

Die folgenden Schritte sind aus [building.md](building.md) übernommen und auf diesen
Fork angepasst. Sowohl Show 8 Gen 1 (`crown`) als auch Gen 2 (`athena`) nutzen den
gleichen 32-Bit-Daemon. Kein Bootimage/Kernelwechsel für den Test erforderlich.
Benötigt werden Linux/WSL, Git und Go 1.27 oder neuer.

```sh
git clone -b feature/music-assistant-family-profiles https://github.com/leonw-04/techo5-music-assistant-multiple-people.git
cd techo5-music-assistant-multiple-people/echod
go test ./...
go vet ./...
mkdir -p ../bin
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o ../bin/echod-arm ./cmd/echod
cd ..
```

Vor der Installation die relevanten Tests und CI prüfen. Eine Sicherung der
bestehenden Geräteeinstellungen erstellen (das normale Exportformat enthält
absichtlich keine Zugangstokens; Tokens separat sicher verwahren).
SSH mit eigenem SSH-Schlüssel in TECHO5 aktivieren; der Test-Bind-Mount ist bis
zum nächsten Neustart gültig:

```sh
DEVICE=192.168.x.y  # IP des TECHO5-Geräts
scp -O bin/echod-arm root@$DEVICE:/run/echod-test
ssh root@$DEVICE 'mount --bind /run/echod-test /usr/local/bin/techo5 && killall techo5'
```

Die bestehende Firmware bleibt auf dem Datenträger unverändert; Neustart des Echo
Show entfernt den temporären Bind-Mount. Die persistenten Konfigurationsänderungen
bleiben bestehen. Keine automatische Installation oder Veröffentlichung signierter
Firmware erfolgt mit diesem Feature-Branch. Für ein dauerhaftes eigenes Release
sind die Schritte in building.md und ein eigener Release-Signaturschlüssel nötig.

## Bekannte Grenzen / Abnahmetests

Der native Stand verwendet die bestehende Bibliothek, ergänzt um eine persönliche Startseite und die bestehende Now-Playing-Darstellung mit aktivem Profil. Der Lautstärkeregler in Now Playing sendet bei Music-Assistant-Musik die Einstellung beim Loslassen über die authentifizierte Player-API; lokale Hardware-Lautstärkesteuerung bleibt geräteseitig. Andere HA-Dashboardkarten und externe HA-Aktionen
bleiben mit ihrer eigenen HA-Identität funktionsfähig. Die Profilbibliothek ist
auf den lokalen Echo Show begrenzt. Kein Test auf einem echten Echo Show oder
einer echten Music-Assistant-Instanz ist durch diese Änderung ersetzt.

Die Testdateien prüfen Profil-CRUD, Migration, Dateirechte, Exportredaktion,
Neustart/aktive Löschung und unterschiedliche API-Anmeldedaten einschließlich
401/403 und nicht erreichbarem Server. Vor dem dauerhaften Einsatz sollten
zusätzlich die UI auf beiden Displaythemen, Rollen auf dem eigenen Server,
Wechsel während Wiedergabe, Queue-Berechtigungen, alle Gerätetags und
Wiedergabe über Sendspin auf echter Hardware geprüft werden.
