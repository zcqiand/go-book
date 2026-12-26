# Go von den Grundlagen zur Praxis - Codelisten

[English](README.md) | [日本語](README.ja.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | Deutsch | [Español](README.es.md)

## Über dieses Buch

Sie kennen die Syntax und können dennoch kein Projekt bauen — eine Wand, an der viele Go-Lernende am selben Punkt anstoßen. Dieses Buch folgt einer zentralen Formel: **Go-Lieferfähigkeit = Sprachfundament + Engineering-Kompetenz**. Anhand zweier realer, laufender Go-Projekte auf Unternehmensniveau als Trägerprojekte führt es in fünf Bänden und 38 Kapiteln durch den gesamten Weg in die Produktion — Projektstruktur, Typmodellierung, Contract-First-Entwicklung, Authentifizierung und Mandantenfähigkeit, SQL-Migrationen, CI-Qualitätsgates, Lasttests und Performance-Tuning sowie Security-Härtung.

Das Buch richtet sich an Entwickler mit Grundlagen in einer beliebigen Backend-Sprache, die Go anhand echter Projekte lernen wollen: Einsteiger, die bei „Ich habe ein Syntax-Tutorial abgeschlossen und kann trotzdem nichts bauen“ hängen geblieben sind, ebenso wie berufstätige Backend-Entwickler, die Go-Services bis zum Launch bringen müssen. Go-Erfahrung ist nicht erforderlich — das Buch beginnt beim Engineering-Fundament. Es ist keine Syntax-Kurzanleitung; vermittelt werden die Engineering-Pipeline und Entscheidungsmethoden. Leser ohne Programmiergrundlagen sollten zuerst einen Einsteigerkurs in einer beliebigen Sprache abschließen.

Nach der Lektüre haben Sie eine moderne Go-Engineering-Vorlage auf der Festplatte: einen von Grund auf gebauten HTTP-Service mit contract-first Codegenerierung, ein von Hand gegen die Standardbibliothek geschriebenes HS256-Tokenpaar, eine echte Behebung der N+1-Abfrage im Rollen-Menübaum, beide Projekte durch Containerisierung, CI-Qualitätsgates und Lasttest-Tuning bis in die Produktion geführt und schließlich eine echte SSO-Single-Sign-On-Integration zwischen den beiden Systemen.

## Merkmale dieses Buchs

- **Zwei reale Produktions-Repositories auf Unternehmensniveau ziehen sich durch das gesamte Buch.** Das Management-System-Repository (Geschäftsprozess-Stil) und das Identity-Plattform-Repository (Plattform-Fundament-Stil) werden bewusst in zwei unterschiedlichen Formen gehalten; die Ergebnisse jedes Kapitels landen auf einem lauffähigen Repository, das Sie klonen, ausführen und bis zu einem eingefrorenen Tag zurückverfolgen können.
- **Modernes Go, direkt auf den Punkt gebracht.** Themen, die ältere Lehrbücher auslassen — die `modules tool`-Direktiven von Go 1.26, Generics, die Routing-Erweiterungen von 1.22 — werden jeweils klar erklärt.
- **Echte Engineering-Konventionen, so vermittelt, wie sie sind.** Konventionen wie „keine Drittanbieter-JWT-Bibliotheken, HS256 von Hand auf Basis der Standardbibliothek“ werden samt Begründung geliefert, einschließlich der Abwägungen.
- **Die komplette Produktionspipeline bis zum Ende.** Vierstufige Qualitätsgates stoppen schlechte Commits; OpenAPI-Vertragssnapshots und Breaking-Change-Erkennung gehen in die Pipeline; drei pprof-Flammgraphen-Analysen zur Bottleneck-Suche, Fault-Injection-Übungen und Circuit-Breaker-Governance kommen mit vollständigen Aufzeichnungen.
- **Jedes Kapitel hat ein konkretes Ergebnis.** Kein Katalogisieren à la „Dieses Kapitel führt Konzept X ein“; das Buch enthält die praktischen Messungen des Autors (Toolchain-Laufzeiten, die Kurve von bcrypt-Kostenfaktor zu Latenz, Vorher/Nachher-Vergleiche von Lasttests und weitere Versuchsprotokolle).
- **„Evolution-Meilenstein“-Kapitel entsprechen realen Erweiterungsentscheidungen.** Caching, Message Queues, WebSocket und Volltextsuche beginnen jeweils mit „Warum erst jetzt einführen?“ und gehen dann zu „Wie einführen?“ über.

## Fall-Repositories

Dieses Repository enthält kapitelweise Codeauszüge, keine vollständigen Projekte. Für die vollständig lauffähigen Systeme nutzen Sie die beiden Fall-Repositories unten; Lieferergebnisse im Buch sind an eingefrorene Tags gebunden.

- lab-management-system-go (Labormanagementsystem für Bauwesen; Projekt 1, Managementsystem, Geschäftsprozess-Stil, v0.2.6-20261210): behandelt Engineering-Fundament, contract-first Entwicklung, Authentifizierungsvergleiche und Volltextsuch-Szenarien — https://github.com/zcqiand/lab-management-system-go
- saas-identity-platform-go (SaaS-Identitätsplattform für mehrere Mandanten und Anwendungen; Projekt 2, Identitätsplattform, Plattform-Fundament-Stil, v0.2.6-20261215): behandelt Mandantenmodellierung, handschriftliches JWT, Produktionsreife der Datenschicht und SSO-Token-Governance — https://github.com/zcqiand/saas-identity-platform-go

## Zu den Codelistings

Alle Codelistings aus dem Buch sind in diesem Verzeichnis gesammelt und entsprechen den Überschriftenblöcken „代码清单 N-M“ (Listing N-M) im Manuskript.

### Laufzeitumgebung

```bash
- Sprache und Toolchain: Go 1.26 (die in den go.mod beider Repositories festgeschriebene Version); Tool-Abhängigkeiten werden über die `tool`-Direktive der modules festgeschrieben und als `go tool oapi-codegen` aufgerufen; die Verifikationsdatenbank auf Kapitalebene ist ein lokales PostgreSQL.
- Kernabhängigkeiten: oapi-codegen v2.8.1 (contract-first Codegenerierung, std-http-server + models), GORM v1.31.2 mit postgres driver v1.6.3; CI-Qualitätsgates nutzen staticcheck 2026.2.2 und golangci-lint 2.16.0.
- Deployment-Form: statische Go-Binaries; Containerisierung und Image-Verkleinerung werden in Band 4 direkt behandelt.
- Erster Lauf: lab/ch001/toolchain-baseline/baseline in diesem Repository ist eine vollständige Checkout-Kopie des Managementsystem-Repositorys an seinem eingefrorenen Tag. Wechseln Sie in dieses Verzeichnis und führen Sie nacheinander go build ./..., go vet ./... und go test ./... aus, um den ersten Lauf des Toolchain-Trios abzuschließen.
```

### Verzeichnisstruktur

```
src/
├── 代码清单1-* … 代码清单37-*   # Kapitel 1-37, insgesamt 137 Listing-Dateien (benannt als „代码清单N-M_ Beschreibung.Erweiterung“, d. h. ListingN-M_description.ext)
└── extracted_code_manifest.json   # Index aller Listings (title/lang/chapter_file/line/extracted_file/source)
```
