---
description: Grant passwordless sudo for apt-get/apt so the agent can install system tools
argument-hint: ""
---
Run the following command to grant passwordless sudo for package management:

```bash
echo "${USER} ALL=(ALL) NOPASSWD: /usr/bin/apt-get, /usr/bin/apt" | sudo tee /etc/sudoers.d/pi-dev
sudo chmod 440 /etc/sudoers.d/pi-dev
```

This writes a sudoers rule that lets the agent run `apt-get` and `apt` without a password prompt. The rule is scoped to those two commands only.

Verify it worked:

```bash
sudo -l | grep NOPASSWD
```