; Death & Metal installer (Inno Setup 6). Built by scripts\package.ps1, which passes /DAppVersion=<version>;
; it expects the packaged files in dist\DeathAndMetal-<version>-windows-amd64\ (D-066, D-067).
;
; The installer asks where to install (by default for the current user only, in
; %LOCALAPPDATA%\Programs\DeathAndMetal, so it needs no administrator rights; the wizard offers
; "for all users" too), copies DeathAndMetal.exe, README.txt and CREDITS.md, adds the Start Menu
; shortcuts and an entry in Windows' "Installed apps", and can launch the game when it ends.

#ifndef AppVersion
  #define AppVersion "0.1.0"
#endif
; The name players see has an ampersand. File and folder names do not (DeathAndMetal): an & in a
; path troubles scripts and command lines.
#define AppName "Death & Metal"
#define AppFile "DeathAndMetal"
#define AppExe "DeathAndMetal.exe"
#define Publisher "Full Moon Games"
#define Source "..\dist\" + AppFile + "-" + AppVersion + "-windows-amd64"

[Setup]
; Never change this id: it is how Windows knows a newer setup is the same game (an upgrade).
AppId={{2B742434-755A-4FD5-99F8-B76FD8C4D45F}
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#AppVersion}
AppPublisher={#Publisher}
AppPublisherURL=https://github.com/FullMoonGames/GameOff2026
AppSupportURL=https://github.com/FullMoonGames/GameOff2026
VersionInfoVersion={#AppVersion}.0
VersionInfoCompany={#Publisher}
VersionInfoDescription={#AppName} setup
VersionInfoProductName={#AppName}

DefaultDirName={autopf}\{#AppFile}
DefaultGroupName={#AppName}
DisableProgramGroupPage=yes
DisableDirPage=auto
UninstallDisplayIcon={app}\{#AppExe}
UninstallDisplayName={#AppName}
SetupIconFile=icon.ico

OutputDir=..\dist
OutputBaseFilename={#AppFile}-Setup-{#AppVersion}
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern

; No administrator needed by default; the player can choose "for all users" in the first dialog.
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
; An upgrade over a running game closes it first.
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "{#Source}\{#AppExe}"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Source}\README.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Source}\CREDITS.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#AppName}"; Filename: "{app}\{#AppExe}"; WorkingDir: "{app}"
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\{#AppExe}"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#AppExe}"; Description: "{cm:LaunchProgram,{#AppName}}"; WorkingDir: "{app}"; Flags: nowait postinstall skipifsilent

[Code]
// The game keeps its save and settings in %APPDATA%\GameOff2026, outside the install folder.
// Uninstalling leaves them unless the player says otherwise.
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Dir: String;
begin
  if CurUninstallStep = usPostUninstall then
  begin
    Dir := ExpandConstant('{userappdata}\GameOff2026');
    if DirExists(Dir) then
      if MsgBox('Also delete your saved game and settings?', mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
        DelTree(Dir, True, True, True);
  end;
end;
