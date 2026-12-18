# Manual: Settings

form.md has four places for settings, from the most personal to the whole instance. Each is a command, so the command palette (Shift+Mod+P) finds them by name.

| Where | Opens with | Who |
| --- | --- | --- |
| Preferences | File > Preferences, or Settings... in the Mac's form.md menu | You, on this device |
| Account settings | Mod+, or the account menu | You, everywhere you sign in |
| Workspace settings | The command Workspace settings, or the workspace's menu | Workspace admins; members see what they may change |
| Admin settings | The command Admin settings, for an instance admin | The instance admin (the desktop app's owner is one) |

## Preferences

| Group | Settings |
| --- | --- |
| Appearance | **Light theme** and **Dark theme**, **Accent colour** or **Custom colour**, **High contrast** (stronger text and borders), **Density** (Compact, Standard, Comfortable), **Interface size** |
| Language and time | **Language** (or **Automatic (browser)**), **Region**, **Clock** (or **Automatic (from language)**), **Start week on Monday** |
| On startup | **Home** or **Continue where you left off** |
| Privacy | **Show my name in page analytics** |
| Desktop app | On Linux, the titlebar choice (form.md's own, or the desktop's with the menus in a row under it) and **Add to the applications menu (AppImage)**, with **Reload now** where a change needs it |

The interface and mail are in 26 languages.

## Account settings

| Tab | What is in it |
| --- | --- |
| Profile | **Identity** (name and picture: **Upload picture**, **Remove picture**), **Email** (changing it needs your current password), **Password** (**Change password**; a new password signs out every other session and revokes your API tokens; an account with **No password set yet**, such as the desktop app's owner, sets its first one without a current one) |
| Notifications | **Email** (unread notifications by email when you have not opened form.md for a while) and **Push notifications** for this browser (**Turn on for this browser**, **Send a test**) |
| Security | **Two-factor sign-in** with an authenticator app (scan the QR code or type the key, enter the six-digit code, save the recovery codes) and **Signed-in devices** (**Sign out every other device**) |
| API tokens | **New token** (**Read only** or **Read and write**), shown once (**Copy token**); **Your tokens** with **Revoke**. A token can only narrow what you can do. Links to the **API reference** and the **OpenAPI document** ([[API-and-agents]]) |
| Connected apps | Apps and agents connected to your account through OAuth, and their access |
| Advanced | For people who connect scripts and agents: **Show developer tools**, the slash menu choice, and similar switches |

## Workspace settings

| Section | What is in it |
| --- | --- |
| Workspace | Name and icon (**Choose icon**) |
| Sidebar | How the sidebar is arranged for this workspace (for example **One tree**) |
| New accounts | Whether new accounts join this workspace |
| Members | **Invite people** by email or **Link only**, roles (**Admin**, **Member (can edit)**, **Read only here**), **Open invitations** (**Cancel invitation**) |
| Groups | **New group** and **Create group**, for sharing with many people at once |
| What agents may do here | From **No agents at all** to **Anything they were granted**, or **Only signed-in connections** |
| AI | **AI features in this workspace** |
| Workspace rules | Rules agents follow here, which a workspace admin adds |
| Import and export | **Import** and **Export workspace** ([[Manual-Import-and-Export]]) |
| Emergency access log | When an instance admin used emergency access to this workspace |
| Leave or delete | **Leave workspace**, **Delete workspace** |

The same dialog has tabs for published sites and custom domains, outgoing webhooks, page analytics, the audit log and single sign-on for the workspace.

## Admin settings

| Tab | What is in it |
| --- | --- |
| General | **Instance** name, **Housekeeping** (**Empty the trash after (days)**), **Public tunnel** and **Tunnel status** ([[Tunnel]]), **Who may create an account?** (**By invitation only**, **Allowed email domains**), single sign-on (**Google**, **Microsoft**, **Other single sign-on (OpenID Connect)**, **SAML 2.0**), **Sending mail** with **Test** ([[Mail]]), automatic HTTPS ([[TLS-and-ACME]]) |
| Users | Every account: **Create user**, **Instance role**, **Deactivate**, **Delete user**, **Hand over or delete** |
| Workspaces | **Workspace access**, **Your emergency access** (**End now**), **Workspaces with nobody in charge** (**Adopt**), **Shared workspaces** |
| AI | Providers (**Add a provider**: kind, **Base URL**, **API key**), **Default model**, **Requests per person per hour**, a search service for web answers ([[Manual-Agents-and-AI]]) |
| Cloud sync | One workspace on several computers through a synced folder ([[Cloud-sync]]) |
| About | **This instance** (version, **Check for new versions**) and **Backup** (**Download a backup**, [[Backup-and-restore]]) |

Running an instance is on [[Operations]], [[Encryption]] and [[Configuration]].

## Related

[[User-Manual]] · [[Manual-Workspace]] · [[Configuration]]
