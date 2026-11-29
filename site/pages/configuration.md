# Configuration

Every setting works as in upstream Vikunja: it comes from `config.yml` or from an environment variable, and the environment variable wins. This page covers what the fork adds. For the generic settings (database, mail, authentication, CORS, rate limits and so on) see upstream's [configuration options](https://vikunja.io/docs/config-options/); they are upstream's documentation and describe upstream's releases.

The complete, current list of keys with their comments is [`config-raw.json`](../../config-raw.json) in the repository. `config.yml.sample` is generated from it, so the JSON is the file to read.

## Settings you should always look at

These are upstream keys, but a working install of the fork depends on them:

| Key | Why it matters |
|---|---|
| `service.publicurl` | The address people use. Links in e-mails and incoming webhook addresses are built from it. |
| `service.secret` | Signs tokens. If it is unset, a random one is created at every start and all tokens become invalid on restart. Encrypted project secrets of automation rules depend on it as well. |
| `service.ipextractionmethod`, `service.trustedproxies` | Which client address the server uses. The per-IP limits of public forms and webhooks rely on it. See [behind a reverse proxy](getting-started.md#behind-a-reverse-proxy). |
| `database.type` and the other `database.*` keys | SQLite by default; PostgreSQL is the other tested choice. MySQL and MariaDB are compatible by design but not tested. See [choosing a database](getting-started.md#choosing-a-database). |
| `files.basepath` | Where attachments are stored. The image sets the root path to `/app/vikunja/`. |

{{include docs/modules/README.md | Configuration keys at a glance}}

## No license key

Upstream gates a few optional features behind `license.key`. In this fork nothing reads the key, so the setting has no effect even though it is still listed in `config-raw.json`.

## A sample project for the first account

The first account created on an empty instance gets a project called "Sample project" ("Örnek proje" in Turkish) that shows the fork's features with ready-made examples, so a new user can learn by clicking through it:

- tasks whose descriptions say what each one demonstrates and what to try, with labels, priorities, start and end dates, an assignee, two subtasks, a blocking and a related task, a comment and a done task;
- the default Kanban view with cards in different columns, and a second Kanban view whose columns are the workflow statuses;
- one custom field of every type, each with a value;
- a workflow with five statuses, a transition that asks for a comment and a transition that needs an approval, with the user as approver, and tasks in different statuses;
- two automation rules: one that runs only when started by hand on a task (it raises the priority and adds a comment), and one that is switched off;
- a project dashboard with six widgets;
- a request form that is switched off and open to project members only, so the sample does not make the instance reachable from outside.

The texts are in the language of that account (English when the fork has no translation for it). The sample is an ordinary project: change, archive or delete it. Its three labels belong to the account and stay when the project is deleted. Only done tasks have a due date and no task has a reminder, so the sample never sends overdue or reminder e-mails.

It is made once per instance, in its own transaction right after the account was created, whichever way the account was made: registration, an invite link, the admin interface, `vikunja user create`, or a first sign-in through OpenID Connect or LDAP. Later accounts get nothing, and so does an instance that already has accounts when it is upgraded. If building the sample fails, the error is logged and the account is not affected. A deleted sample does not come back. To start with an empty instance, turn it off before the first account is created:

```yaml
service:
  sampleproject: false
```

or `VIKUNJA_SERVICE_SAMPLEPROJECT=false`.

## Hiding the API server on the login page

The pages of the web frontend that are shown before signing in (login, registration, password reset, OpenID Connect and link share sign-in) show the API server they talk to, with a link to change it. When the frontend is only ever used with this instance (for example a single OpenID Connect provider and `auth.local.enabled: false`), turn the line off:

```yaml
service:
  showapiconfig: false
```

or `VIKUNJA_SERVICE_SHOWAPICONFIG=false`. The default `true` keeps upstream's behaviour. The value is published as `show_api_config` in `/api/v1/info` and `/api/v2/info`. The desktop app is not affected: it shows the server once one was chosen. The error page shown when the frontend cannot reach the API keeps its address field. A browser that was earlier switched to another server that also turns the line off has no way back on that page; clearing the site data of the browser resets it.
