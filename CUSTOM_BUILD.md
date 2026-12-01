# Pocket Linux — custom non-JIT build

This fork retains the upstream ARM64 Linux emulator and terminal, and adds a
dedicated shared project folder via the pinned SwiptermKit VirtioFS API.
Upstream GPL and attribution remain in LICENSE and README.md. Pocket Linux is
an independent derivative, not an official upstream release.

## Build / install

On branch `custom/nonjit-files`, open Actions → Build Pocket Linux (non-JIT).
The push workflow builds an unsigned ARM64 device IPA. Download the artifact
and extract the IPA. Re-sign using your own device-authorized Distribution
profile; replace the placeholder bundle ID with the profile's explicit App ID.
Keep the memory-limit and virtual-addressing entitlements only if supported by
that profile. No private keys, profile, or passwords are needed by CI.
No extension or App Group is required. An unsigned IPA cannot be installed as-is.

## Shared project folder

1. Launch the installed app and finish Linux setup.
2. In iOS Files, open On My iPhone → Pocket Linux → Projects.
3. Copy a project into this folder, then in the terminal run:
   `cd /mnt/ios-projects && ls -la`.
4. Files created there from Linux should appear in Files, and vice versa.
   Use Settings → Shared Projects to see the mount result.
5. If VirtioFS is unavailable, the app continues booting and shows an error;
   use the upstream project transfer mechanisms or a VirtioFS-capable kernel.

The folder is shared across containers; do not put secrets there unless you
want all running containers to have access. The mountpoint is reserved; do not
store independent files at that path on the guest disk. Do not edit the same
file concurrently in both apps. iOS filesystem semantics (case sensitivity,
ownership, permissions, and caching) can differ from Linux ext4; build inside
the guest filesystem if a tool needs those semantics.

This is not exposure of the whole Linux rootfs. The ext4 disk stays private and
is never mounted independently by an extension while Linux is running.
Full rootfs integration is deferred until an extension-compatible signing
profile and a safe runtime bridge are available.

## Verification checklist

CI verifies the device archive, Info.plist file sharing flags, arm64 Mach-O
platform, and IPA integrity. Physical-device testing remains required:
- Launch without JIT/debugger/Swipt; boot an installed distribution.
- Copy a folder from Files, read and create files in /mnt/ios-projects.
- Rename/delete in both directions; test large files, symlinks and permissions.
- Restart and switch containers; verify persistence and mount status.
- Try a kernel without VirtioFS and verify the boot continues.
- Verify signing and install using the actual Distribution profile.

The pinned SwiptermKit revision is 4bd59df4c5fea20a59fe64c321c67b3c2a39b964.
