# ZCRYPT · 0.π.0426

[English](#english) · [Deutsch](#deutsch) · [Русский](#русский)

![Version](https://img.shields.io/badge/version-0.π.0426-informational)
![AEGIS](https://img.shields.io/badge/aegis-0.β.0526-blue)
![License](https://img.shields.io/badge/license-0BSD-brightgreen)
![Status](https://img.shields.io/badge/status-prototype-orange)
![Platform](https://img.shields.io/badge/platform-Solaris-yellow)
![Platform](https://img.shields.io/badge/platform-FreeBSD-red)
![Platform](https://img.shields.io/badge/platform-Linux-orange)
![Platform](https://img.shields.io/badge/platform-Windows-blue)


Batch encryption for backups. GPG under the hood.

---

## English

### Overview

ZCRYPT is a command-line tool for batch encryption and verification
of backup files. It uses **GPG** (GNU Privacy Guard) for all
cryptographic operations — industry-standard, audited, proven.

No custom cryptography. No experimental algorithms.

### Project Structure

```text
zcrypt/
├── spec/                 Brainware (specification)
│ └── zcrypt.md           Brainware 0.β.0426
├── src/                  Source code
│ └── zcrypt.go           CLI tool
├── README.md             This file
└── LICENSE               0BSD
```


### Usage

```bash
# Encrypt a single file
zcrypt seal document.txt --recipient 0xABCD1234

# Encrypt a directory recursively
zcrypt seal /data/backup/ --recipient 0xABCD1234

# Sign and encrypt
zcrypt seal document.txt --recipient 0xABCD1234 --sign 0xFEED5678

# Decrypt
zcrypt open document.txt.zcrypt

# Verify all encrypted files in a directory
zcrypt verify /data/backup/ --recipient 0xABCD1234
```

### Current Target Platform
The YOL workstation (SPARC T4 + Solaris 11.4) is under construction.
Current development and testing is performed on **Solaris i86pc**.

Compatibility with Solaris/SPARC will be verified once the hardware
is operational.

### Build

```bash
cd src
go build -o zcrypt zcrypt.go
```

### Dependencies
- GPG (GnuPG)
- Go 1.21+

### Versioning

This project follows the **AEGIS** semantic versioning standard.
Version 0.π.0426 means: prototype stage, brainware from April 2026.

See: [AEGIS 0.β.0526](!https://github.com/lexs-works/AEGIS)

## Deutsch

### Übersicht

ZCRYPT ist ein Kommandozeilenwerkzeug zur Stapelverschlüsselung und
-überprüfung von Backup-Dateien. Es verwendet **GPG** (GNU Privacy Guard)
für alle kryptografischen Operationen — Industriestandard, geprüft,
bewährt.

Keine eigene Kryptographie. Keine experimentellen Algorithmen.

### Projektstruktur

```text
zcrypt/
├── spec/               Brainware (Spezifikation)
│   └── zcrypt.md       Brainware 0.β.0426
├── src/                Quellcode
│   └── zcrypt.go       CLI-Werkzeug
├── README.md           Diese Datei
└── LICENSE             0BSD
```

### Verwendung

```bash
# Eine einzelne Datei verschlüsseln
zcrypt seal dokument.txt --recipient 0xABCD1234

# Ein Verzeichnis rekursiv verschlüsseln
zcrypt seal /data/backup/ --recipient 0xABCD1234

# Signieren und verschlüsseln
zcrypt seal dokument.txt --recipient 0xABCD1234 --sign 0xFEED5678

# Entschlüsseln
zcrypt open dokument.txt.zcrypt

# Alle verschlüsselten Dateien überprüfen
zcrypt verify /data/backup/ --recipient 0xABCD1234
```

### Aktuelle Zielplattform

Die YOL-Workstation (SPARC T4 + Solaris 11.4) befindet sich im Aufbau.
Die aktuelle Entwicklung und das Testen erfolgt auf **Solaris i86pc**.

Die Kompatibilität mit Solaris/SPARC wird überprüft, sobald die Hardware
betriebsbereit ist.

### Build

```bash
cd src
go build -o zcrypt zcrypt.go
```

### Abhängigkeiten

- GPG (GnuPG)
- Go 1.21+

### Versionierung

Dieses Projekt folgt dem **AEGIS**-Versionsstandard.
Version 0.π.0426 bedeutet: Prototyp-Stadium, Brainware vom April 2026.

Siehe:[AEGIS 0.β.0526](!https://github.com/lexs-works/AEGIS)

## Русский

### Обзор

ZCRYPT — утилита командной строки для пакетного шифрования и проверки
целостности резервных копий. Использует **GPG** (GNU Privacy Guard)
для всех криптографических операций — промышленный стандарт,
прошедший аудит и проверенный временем.

Никакой самопальной криптографии. Никаких экспериментальных алгоритмов.

### Структура проекта

```text
zcrypt/
├── spec/               Brainware (спецификация)
│   └── zcrypt.md       Brainware спецификация 0.β.0426
├── src/                Исходный код
│   └── zcrypt.go       CLI-утилита
├── README.md           Этот файл
└── LICENSE             0BSD
```

### Использование

```bash
# Зашифровать один файл
zcrypt seal document.txt --recipient 0xABCD1234

# Рекурсивно зашифровать директорию
zcrypt seal /data/backup/ --recipient 0xABCD1234

# Подписать и зашифровать
zcrypt seal document.txt --recipient 0xABCD1234 --sign 0xFEED5678

# Расшифровать
zcrypt open document.txt.zcrypt

# Проверить все зашифрованные файлы в директории
zcrypt verify /data/backup/ --recipient 0xABCD1234
```

### Текущая платформа

Рабочая станция YOL (SPARC T4 + Solaris 11.4) в процессе сборки.
Текущая разработка и тестирование ведутся на **Solaris i86pc**.

Совместимость с Solaris/SPARC будет проверена после ввода оборудования
в эксплуатацию.

### Сборка

```bash
cd src
go build -o zcrypt zcrypt.go
```

### Зависимости

- GPG (GnuPG)
- Go 1.21+

### Версионирование

Проект следует стандарту версионирования **AEGIS**.
Версия 0.π.0426 означает: стадия прототипа, brainware
от апреля 2026 года.

См.: [AEGIS 0.β.0526](!https://github.com/lexs-works/AEGIS)

## License

ZCRYPT is distributed under the BSD Zero Clause License (**0BSD**).

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES.