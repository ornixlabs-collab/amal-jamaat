# Amal Muhasabah for the desktop

The Flutter desktop app (Linux, Windows, macOS). This first version is the Jamaat control panel for Owners and Deputies:

- **Overview**: counts for the whole platform, last week's main groups, recent changes.
- **Group tree**: every group; new groups and sub-groups, pause and resume, invite codes, delete.
- **Reports**: a group's scores for today, 7 or 30 days, lowest first.
- **People and roles**: who holds the Owner and Deputy roles; Owners give and remove them.
- **Ecosystem**: sign-up mode, who opens main groups, how long reports are kept, what Deputies may do, notices.
- **Safety and audit**: every role and settings change.

Sign in with the account's 12 recovery words. They are kept in the system keychain (Keychain on macOS, Credential Manager on Windows, the Secret Service such as GNOME Keyring on Linux), never in a file, and never sent: the app signs a challenge with the key made from them. Linking with the phone by a QR code comes later.

Bangla by default with Bengali digits, English from the sidebar. Light and dark follow the system.

## Develop

```
flutter test
flutter run -d linux        # or windows, macos
```

Linux builds need `clang cmake ninja-build pkg-config libgtk-3-dev libsecret-1-dev`. To fill in the server address on first start:

```
flutter build linux --release --dart-define=JAMAAT_URL=https://jamaat.example.org
```

To look at every screen without a server, `CAPTURE_DIR=/tmp/shots flutter test test/visual` renders them to PNG files.

## Licences

The code is MIT, like the rest of this repository. Anek Bangla is under the SIL Open Font License (`assets/fonts/OFL.txt`).
