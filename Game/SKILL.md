---
name: legenz-godot
description: Edit one LeGenZ screen, game control or player interaction in the Godot 4.8 Standard project.
---

# Client work

Import `project.godot`. Start at `main.tscn`. Use the route table in `navigation/app_root.gd` to find a screen.

- Put each action in the folder that owns it. Use a file such as `social/party_invitation.gd` for the single request that sends an invite. Keep layout in the relevant view. Avoid generic utility scripts for unrelated actions.
- For a mini-game, add its own scene under `minigames/<role>/`. Select or extend a focused input script under `minigames/controls/`. Register its stable numeric ID in `minigames/scene_index.gd`. Reuse controls when validation and interaction are identical.
- Emit picks as zero-based option indices in tap order. Text input emits a bounded string. The match stage attaches the current question ID. A different question must reset tentative selections.
- Preserve text focus, touch targets, left-handed controls and reduced motion. Inspect at 1152 × 720 and with larger type. Verify keyboard shortcuts do not submit while a panel is open.
- Run the import, resource scan, screen checks and wire test in [TESTING](../TESTING.md). Inspect render captures after visual changes. Check that exports exclude the test scenes. For browser changes, rebuild Caddy, refresh the tab, enter Practice and try a reconnect. Preserve same-origin requests and verify that the bundled fonts cover all puzzle shapes.
