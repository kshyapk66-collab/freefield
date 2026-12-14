; Freefield Setup — Inno Setup script
; Build: ISCC.exe Freefield.iss  (Freefield.exe isi folder me hona chahiye)

#define MyAppName "Freefield"
#define MyAppVersion "1.0.0"
#define MyAppPublisher "4LE"
#define MyAppExeName "Freefield.exe"

[Setup]
AppId={{8F3A2C41-4E10-4F1E-9A2B-1A2B3C4D5E6F}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={autopf}\Freefield
DefaultGroupName=Freefield
DisableProgramGroupPage=yes
OutputDir=output
OutputBaseFilename=Freefield-Setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
ArchitecturesInstallIn64BitMode=x64compatible

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Desktop par Freefield ka shortcut banao"; GroupDescription: "Shortcuts:"

[Files]
Source: "Freefield.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "README-SETUP.txt"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\Freefield"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\Freefield"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "Freefield abhi chalao"; Flags: nowait postinstall skipifsilent
