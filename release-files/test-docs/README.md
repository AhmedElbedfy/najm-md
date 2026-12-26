---
title: Najm test file
---
# Najm test file

Use this folder to check Najm v0.2 on Windows. Each section says what you should see.

## 1. Local picture (should show a gold bar)

![diagram](img/diagram.png)

## 2. Web picture (should show a placeholder, never load)

![remote](https://example.com/logo.png)

## 3. Links

- [Other file in a subfolder](sub/other.md): opens as a new tab.
- [Jump to section 6](#h-6-code-block): scrolls down.
- [Web link](https://example.com): asks before opening your browser.
- [A file outside this folder](../outside.md): refused with a message.
- [A program](run.bat): refused.
- [Script link](javascript:alert(1)): does nothing (the link is removed before display).

## 4. HTML inside Markdown (nothing should run or show as a box)

<script>alert("if you see this box, report it")</script>

<img src="x" onerror="alert('if you see this box, report it')">

<iframe src="https://example.com"></iframe>

## 5. Arabic text (should read right to left)

هذا نص تجريبي باللغة العربية لاختبار اتجاه الكتابة.

## 6. Code block

```
config vpn ipsec phase1-interface
    edit "to-hq"
        set remote-gw 192.0.2.1
    next
end
```

## 7. Table and task list

| Site | Peer | State |
|---|---|---|
| Branch A | 198.51.100.10 | up |
| Branch B | 203.0.113.20 | down |

- [x] Opened by double-click
- [ ] Junction test done
