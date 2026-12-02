' ARTEX silent boot launcher (no console window).
' Starts PostgreSQL(5433) then artex(8787) in the background.
' Path-independent: resolves its own folder, so it works wherever ARTEX is deployed.
Option Explicit
Dim sh, fso, here, cmd
Set sh = CreateObject("WScript.Shell")
Set fso = CreateObject("Scripting.FileSystemObject")
here = fso.GetParentFolderName(fso.GetAbsolutePathName(WScript.ScriptFullName))   ' ...ARTEXin
cmd = "powershell.exe -NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File """ & here & "artex-boot.ps1"""
sh.Run cmd, 0, False
Set fso = Nothing
Set sh = Nothing
