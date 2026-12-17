# carry

This branch is upstream `pinchtab/pinchtab` main plus our fixes that upstream has not merged
or released. Each fix lives on its own branch off upstream main with an upstream PR, and is
merged into `carry`. dotfiles `scripts/pinchtab-carry` pins a commit of this branch, builds
it and runs it on every box.

Adding a fix: branch off `upstream/main`, open the upstream PR, merge the branch into `carry`,
add a row here, then bump `REF` in `scripts/pinchtab-carry`.

When upstream merges a fix: delete its row, rebuild `carry` from the new upstream main with
the remaining branches, and bump `REF`. When the table is empty, go back to upstream releases.

| branch | upstream | what it fixes | status |
|---|---|---|---|
| fix/screenshot-emulated-viewport | #700 | screenshots capture the emulated viewport, not the window surface | open, no review |
| fix/headless-tabs-visible | #706 | new headless tabs render instead of staying hidden (no rAF) | open, no review |
| fix/service-worker-install | #707 | worker stealth detaches instead of closing service workers mid-install | open, no review |
| fix/no-animations-before-root | #712 | the no-animations style applies on new documents | open, no review |
| fix/instance-emulation-new-tabs | #724 | emulation set without a tab (viewport, media, geolocation, offline, headers) applies to every new tab; media features accumulate | open, no review |
| fix/profile-list-no-walk | not opened | a listing no longer walks every profile directory under the lock, which made the daemon look hung with a few hundred profiles | local |

Already in upstream main, unreleased: #689 (Chrome reopened the last session's tabs).
Coordination: pinchtab/pinchtab discussion #722.
