You can get started by using connection flags or by using a configuration file with the connection parameters.

```sh
$ dblab [flags] 

```

or

```sh
$ dblab [command]

```

## Available Commands

|         `connect`      |  Re-use saved connection profiles  | 
|:----------------------:|:----------------------------:|
|         `help`         |    Help about any command    | 
|       `version`        |  The version of the project  |

## Flags

```
dblab is a terminal UI-based interactive database client for Postgres, MySQL, and SQLite3.

Usage:
  dblab [flags]
  dblab [command]

Available Commands:
  connect     Re-use saved connection profiles
  help        Help about any command
  version     The version of the project

Flags:
      --cfg-name string                   Database config name section
      --config                            Get the connection data from a config file (default locations are: current directory, $HOME/.dblab.yaml or $XDG_CONFIG_HOME/.dblab.yaml)
      --keybindings, -k                   Get the keybindings configuration from the config file (default locations are: current directory, $HOME/.dblab.yaml or $XDG_CONFIG_HOME/.dblab.yaml)
      --db string                         Database name
      --driver string                     Database driver
      --encrypt string                    [strict|disable|false|true] whether data sent between client and server is encrypted
  -h, --help                              help for dblab
      --host string                       Server host name or IP
      --icons                             Get the custom icons definitions from the config file (default locations are: current directory, $HOME/.dblab.yaml or $XDG_CONFIG_HOME/.dblab.yaml)
      --limit uint                        Size of the result set for the table content query (should be greater than zero, otherwise the app will error out) (default 100)
      --pass string                       Password for user
      --port string                       Server port
      --save-as string                    Save the connection as a named profile for later reuse
      --schema string                     Database schema (optional for postgres and oracle only)
      --socket string                     Path to a Unix socket file
      --ssh-host string                   SSH Server Hostname/IP
      --ssh-key string                    File with private key for SSH authentication
      --ssh-key-pass string               Supports connections with protected private keys with passphrase
      --ssh-pass string                   SSH Password (Empty string for no password)
      --ssh-port string                   SSH Port
      --ssh-user string                   SSH User
      --ssl string                        SSL mode
      --ssl-verify string                 [enable|disable] or [true|false] enable ssl verify for the server
      --sslcert string                    This parameter specifies the file name of the client SSL certificate, replacing the default ~/.postgresql/postgresql.crt
      --sslkey string                     This parameter specifies the location for the secret key used for the client certificate. It can either specify a file name that will be used instead of the default ~/.postgresql/postgresql.key, or it can specify a key obtained from an external “engine”
      --sslpassword string                This parameter specifies the password for the secret key specified in sslkey
      --sslrootcert string                This parameter specifies the name of a file containing SSL certificate authority (CA) certificate(s). The default is ~/.postgresql/root.crt
      --timeout string                    in seconds (default is 0 for no timeout), set to 0 for no timeout. Recommended to set to 0 and use context to manage query and connection timeouts
      --trace-file string                 File name for trace log
      --trust-server-certificate string   [false|true] whether the server certificate is checked
  -u, --url string                        Database connection string
      --user string                       Database user
  -v, --version                           version for dblab
      --readonly                            Forces a read-only connection with the target database
      --theme string                      Application theme. Default: cyberpunk
      --wallet string                     Path for auto-login oracle wallet

Use "dblab [command] --help" for more information about a command.
```

## Connection Examples

You can start the app without passing flags or parameters; an interactive command prompt will ask for the connection details.  

![Alt Text](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/dblab-demo.gif){ width="500" : .center }

Otherwise, you can explicitly include the connection details using multiple parameters:

```{ .sh .copy }
dblab --host localhost --user myuser --db users --pass password --ssl disable --port 5432 --driver postgres --limit 50
```
```{ .sh .copy }
dblab --db path/to/file.sqlite3 --driver sqlite
```
```{ .sh .copy }
dblab --host localhost --user system --db FREEPDB1 --pass password --port 1521 --driver oracle --limit 50
```
```{ .sh .copy }
dblab --host localhost --user SA --db msdb --pass '5@klkbN#ABC' --port 1433 --driver sqlserver --limit 50
```

Connection URL scheme is also supported:

```{ .sh .copy }
dblab --url postgres://user:password@host:port/database?sslmode=[mode]
```
```{ .sh .copy }
dblab --url mysql://user:password@tcp(host:port)/db
```
```{ .sh .copy }
dblab --url file:test.db?cache=shared&mode=memory
```
```{ .sh .copy }
dblab --url 'oracle://user:password@localhost:1521/db'
```
```{ .sh .copy }
dblab --url 'sqlserver://SA:myStrong(!)Password@localhost:1433?database=tempdb&encrypt=true&trustservercertificate=false&connection+timeout=30'
```

If you're using PostgreSQL or Oracle, you have the option to define the schema you want to work with. The `--schema` flag is optional: if omitted, dblab will display all schemas the connected user has access to in the sidebar tree. If provided, only that specific schema will be shown.

**Postgres**

```{ .sh .copy }
dblab --host localhost --user myuser --db users --pass password --schema myschema --ssl disable --port 5432 --driver postgres --limit 50
```
```{ .sh .copy }
dblab --url postgres://user:password@host:port/database?sslmode=[mode] --schema myschema
```

**Oracle**

```{ .sh .copy }
dblab --host localhost --user user2 --db FREEPDB1 --pass password --port 1521 --driver oracle --limit 50 --schema user1
```
```{ .sh .copy }
dblab --url 'oracle://user2:password@localhost:1521/FREEPDB1' --schema user1
```

For PostgreSQL, the schema can also be set directly in the connection URL with the `search_path` query parameter, instead of passing `--schema` alongside it. Both forms are equivalent:

```{ .sh .copy }
dblab --url 'postgres://user:password@localhost:5432/database?sslmode=disable&search_path=myschema'
```

The schema the session is currently using is shown in the status bar. If you don't pin a schema — no `--schema` flag, no `schema` field in the config file and no `search_path` in the URL — you can also change it at any time with <kbd>ctrl+s</kbd> — see [Active schema](#active-schema).

You can use the `--readonly` flag to open a connection in read-only mode. This prevents any write operations (INSERT, UPDATE, DELETE, etc.) from being executed, which is useful when you want to safely browse a production database. The same can be achieved via the configuration file by setting `readonly: true` on a database profile (see [Configuration](#configuration)).

```{ .sh .copy }
dblab --host localhost --user myuser --db users --pass password --ssl disable --port 5432 --driver postgres --limit 50 --readonly
```
```{ .sh .copy }
dblab --host localhost --user myuser --db mydb --pass password --ssl disable --port 3306 --driver mysql --limit 50 --readonly
```
```{ .sh .copy }
dblab --db path/to/file.sqlite3 --driver sqlite --readonly
```
```{ .sh .copy }
dblab --host localhost --user system --db FREEPDB1 --pass password --port 1521 --driver oracle --limit 50 --readonly
```
```{ .sh .copy }
dblab --host localhost --user SA --db msdb --pass '5@klkbN#ABC' --port 1433 --driver sqlserver --limit 50 --readonly
```

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/assets/tutorials/images/dblab-read-only.png){ width="700" : .center }

As requested in [#125](https://github.com/danvergara/dblab/issues/125), support for MySQL/MariaDB sockets was integrated.

```{ .sh .copy }
dblab --url "mysql://user:password@unix(/path/to/socket/mysql.sock)/dbname?charset=utf8"
```
```{ .sh .copy }
dblab --socket /path/to/socket/mysql.sock --user user --db dbname --pass password --ssl disable --port 5432 --driver mysql --limit 50
```

Postgres connection through Unix sockets:

```sh
$ dblab --url "postgres://user:password@/dbname?host=/path/to/socket"
$ dblab --socket /path/to/socket --user user --db dbname --pass password --ssl disable --port 5432 --driver postgres --limit 50
```

Now, it is possible to ensure SSL connections with `PostgreSQL` databases. SSL-related parameters have been added, such as `--sslcert`, `--sslkey`, `--sslpassword`, and `--sslrootcert`. More information on how to use such connection flags can be found [here](https://www.postgresql.org/docs/current/libpq-connect.html).

```{ .sh .copy }
dblab --host  db-postgresql-nyc3-56456-do-user-foo-0.fake.db.ondigitalocean.com --user myuser --db users --pass password --schema myschema --port 5432 --driver postgres --limit 50 --ssl require --sslrootcert ~/Downloads/foo.crt
```

### SSH Tunnel

Now, it's possible to connect to Postgres or MySQL (more to come later) databases on a server via SSH using a password or SSH key files.

To do so, 6 new flags have been added to the dblab command:

| Flag                 | Description                                                       |
|----------------------|-------------------------------------------------------------------|
|  --ssh-host          |  SSH Server Hostname/IP                                           |
|  --ssh-port          |  SSH Port                                                         |
|  --ssh-user          |  SSH User                                                         |
|  --ssh-pass          |  SSH Password (Empty string for no password)                      |
|  --ssh-key           |  File with private key for SSH authentication                     |
|  --ssh-key-pass      | Passphrase for protected private key files                        |

#### Examples

Postgres connection via SSH tunnel using a password:

```{ .sh .copy }
dblab --host localhost --user postgres --pass password --schema public --ssl disable --port 5432 --driver postgres --limit 50 --ssh-host example.com --ssh-port 22 --ssh-user root --ssh-pass root
```

Postgres connection via SSH tunnel using an SSH private key file:

```{ .sh .copy }
dblab --host localhost --user postgres --pass password --schema public --ssl disable --port 5432 --driver postgres --limit 50 --ssh-host example.com --ssh-port 22 --ssh-user root --ssh-key my_ssh_key --ssh-key-pass password
```

Postgres connection using the url parameter via SSH tunnel using a password:

```{ .sh .copy }
dblab --url postgres://postgres:password@localhost:5432/users?sslmode=disable --schema public --ssh-host example.com --ssh-port 22 --ssh-user root --ssh-pass root
```

MySQL connection via SSH tunnel using a password:

```{ .sh .copy }
dblab --host localhost --user myuser --db mydb --pass 5@klkbN#ABC --ssl enable --port 3306 --driver mysql --limit 50 --ssh-host example.com --ssh-port 22 --ssh-user root --ssh-pass root
```

MySQL connection via SSH tunnel using an SSH private key file:

```{ .sh .copy }
dblab --host localhost --user postgres --pass password --ssl enable --port 3306 --driver mysql --limit 50 --ssh-host example.com --ssh-port 22 --ssh-user root --ssh-key my_ssh_key --ssh-key-pass passphrase
```

MySQL connection using the url parameter via SSH tunnel using a password:

```{ .sh .copy }
dblab --url "mysql://myuser:5@klkbN#ABC@mysql+tcp(localhost:3306)/mydb" --driver mysql --ssh-host example.com --ssh-port 22 --ssh-user root --ssh-pass root
```

### Configuration

Entering parameters and flags every time you use the tool is tedious, 
so `dblab` provides a couple of flags to help with it: `--config` and `--cfg-name`.

`dblab` is going to look for a file called `.dblab.yaml`. Currently, there are three places where you can drop a config file:

- $XDG_CONFIG_HOME ($XDG_CONFIG_HOME/.dblab.yaml)
- $HOME ($HOME/.dblab.yaml)
- . (the current directory where you run the command line tool)

If you want to use this feature, `--config` is mandatory and `--cfg-name` may be omitted. The config file can store one or multiple database connection sections under the `database` field. `database` is an array; previously it was an object only able to store a single connection section at a time. 

We strongly encourage you to adopt the new format as of `v0.18.0`. `--cfg-name` takes the name of the desired database section to connect with. It can be omitted and its default value will be the first item in the array.

As of `v0.21.0`, SSL connection options are supported in the config file.

```{ .sh .copy } 
dblab --config
```
```{ .sh .copy } 
dblab --config --cfg-name "prod"
```

#### Key bindings configuration

Key bindings can be configured through the `.dblab.yaml` file. There is a field called `keybindings` where key bindings can be modified. By default, the keybindings are not loaded, so you need to use the `--keybindings` or `-k` flag to load them.

Bindings are grouped by the part of the UI they belong to, so every panel can be rebound independently of the others:

| Section | What it controls |
|---------|------------------|
| `keybindings` (top level) | `help`, `quit`, `history`, `fullscreen` and `schemas`, which are global |
| `keybindings.navigation` | moving focus between the three panels |
| `keybindings.editor` | the Vim-style query editor: cursor motion in normal mode, mode switching, and query execution |
| `keybindings.sidebar` | jumping to the top / bottom of the sidebar tree |
| `keybindings.resultset` | tab switching and horizontal motion in the result set panel |

Every field has a default value, so you only need to list the ones you want to change; anything you leave out falls back to the default shown in the [example below](#dblabyaml-example). The list of the available key bindings belongs to the [bubbletea](https://github.com/charmbracelet/bubbletea) library. Specifically, see the [KeyNames map](https://github.com/charmbracelet/bubbletea/blob/1ed724a2d1316ace504f87a2f0bbbcc189d280f6/key.go#L15) for an accurate reference.

##### Migrating from the flat layout

Key bindings used to be partly flat: `next-tab`, `prev-tab`, `page-top`, `page-bottom`, `end-of-line` and `beginning-of-line` sat at the top level of `keybindings` and were shared by more than one panel. They now live under the panel that uses them:

| Old (top level) | New |
|-----------------|-----|
| `next-tab` | `resultset.next-tab` |
| `prev-tab` | `resultset.prev-tab` |
| `beginning-of-line` | `resultset.line-start` and `editor.line-start` |
| `end-of-line` | `resultset.line-end` and `editor.line-end` |
| `page-top` | `sidebar.go-top` (plus `editor.go-top` and `resultset.go-top`) |
| `page-bottom` | `sidebar.go-bottom` (plus `editor.go-bottom` and `resultset.go-bottom`) |

The old top-level fields are no longer read: if your config still sets them, those bindings silently fall back to their defaults. Two things to be aware of while migrating:

- The sidebar's jump-to-top / jump-to-bottom defaults changed from <kbd>g</kbd> / <kbd>G</kbd> to <kbd>alt+k</kbd> / <kbd>alt+j</kbd>, which leaves <kbd>g</kbd> / <kbd>G</kbd> free for the editor and the result set.
- The editor gained `line-start`, `line-end`, `go-top` and `go-bottom`. These motions already worked, but were hardcoded to <kbd>0</kbd>, <kbd>$</kbd>, <kbd>g</kbd> and <kbd>G</kbd>; they are now configurable.

The previously deprecated top-level `execute-query` field is gone as well — use `execute-query` under `keybindings.editor`.

#### Custom icons configuration

The sidebar tree icons for database objects can be customized through the `icons` section of the `.dblab.yaml` file. By default, custom icons are not loaded from the config file, so pass the `--icons` flag to enable them (this is a persistent flag, so it works with both `dblab` and `dblab connect`):

```{ .sh .copy }
dblab --config --icons
```
```{ .sh .copy }
dblab connect --icons
```

The supported keys and their built-in defaults are:

| Key | Object type | Default |
|-----|-------------|---------|
| `database` | Database node | `⛃` |
| `schema` | Schema node | `📁` |
| `table` | Table node | `📋` |
| `view` | View node | `📑` |

Each value can be any string — Nerd Font Unicode escapes (such as `"\ueace"`), emojis, or plain text characters (such as `"D"`, `"S"`, `"T"`, `"V"`).

!!! note

    When `--icons` is enabled, the `icons` map from `.dblab.yaml` replaces the built-in defaults rather than merging with them. Define all four keys (`database`, `schema`, `table`, `view`) if you want an icon displayed for every object type; omitting a key leaves that object type without an icon.

#### .dblab.yaml example

```{ .yaml .copy } 
database:
  - name: "test"
    host: "localhost"
    port: 5432
    db: "users"
    password: "password"
    user: "postgres"
    driver: "postgres"
    # optional for postgres and oracle
    # if omitted, all accessible schemas are shown
    schema: "myschema"
    # optional: set to true to force a read-only session
    readonly: true
  - name: "prod"
    # example endpoint
    host: "mydb.123456789012.us-east-1.rds.amazonaws.com"
    port: 5432
    db: "users"
    password: "password"
    user: "postgres"
    schema: "public"
    driver: "postgres"
    ssl: "require"
    sslrootcert: "~/.postgresql/root.crt."
  - name: "oracle"
    host: "localhost"
    port: 1521
    db: "FREEPDB1"
    schema: "user1"
    password: "password"
    user: "user2"
    driver: "oracle"
    ssl: "enable"
    wallet: "path/to/wallet"
    ssl-verify: true
  - name: "sqlserver"
    driver: "sqlserver"
    host: "localhost"
    port: 1433
    db: "msdb"
    password: "5@klkbN#ABC"
    user: "SA"
  - name: "ssh-tunnel"
    host: "localhost"
    port: 5432
    db: "users"
    password: "password"
    user: "postgres"
    schema: "public"
    driver: "postgres"
    ssh-host: "example.com"
    ssh-port: 22
    ssh-user: "ssh-user"
    ssh-pass: "password"
  - name: "realistic-ssh-example"
    host: "rds-endpoint.region.rds.amazonaws.com"
    port: 5432
    db: "database_name"
    user: "db_user"
    password: "password"
    schema: "schema_name"
    driver: "postgres"
    ssl: "require"
    ssh-host: "bastion.host.ip"
    ssh-port: 22
    ssh-user: "ec2-user"
    ssh-key-file: "/path/to/ssh/key.pem"
    ssh-key-pass: "hiuwiewnc092"
# should be greater than 0, otherwise the app will error out
limit: 50
# application theme: cyberpunk, catppuccin, tokyonight, gruvbox, nord, dracula, monokai, onedark
theme: "cyberpunk"
# custom sidebar tree icons (loaded when passing --icons; supports Nerd Font escapes, emojis, or plain text)
icons:
  database: "\ueace"
  schema: "\ued75"
  table: "\uebb7"
  view: "\uea70"
keybindings:
  help: '?'
  quit: 'ctrl+c'
  history: 'alt+h'
  fullscreen: 'alt+f'
  # opens the active schema picker (postgres and oracle only)
  schemas: 'ctrl+s'
  # moving focus between the three panels
  navigation:
    up: 'ctrl+k'
    down: 'ctrl+j'
    left: 'ctrl+h'
    right: 'ctrl+l'
  # the query editor, in normal mode
  editor:
    up: 'k'
    down: 'j'
    left: 'h'
    right: 'l'
    line-start: '0'
    line-end: '$'
    go-top: 'g'
    go-bottom: 'G'
    word-forward: 'w'
    word-end: 'e'
    word-backward: 'b'
    insert: 'i'
    normal: 'esc'
    append: 'a'
    append-line-end: 'A'
    insert-line-start: 'I'
    open-line-below: 'o'
    open-line-above: 'O'
    undo: 'u'
    redo: 'U'
    execute-query: 'ctrl+e'
    execute-single-query: 'ctrl+r'
    save: 'ctrl+w'
    open: 'ctrl+o'
  # the database tree on the left
  sidebar:
    go-top: 'alt+k'
    go-bottom: 'alt+j'
  # the result set panel and its metadata tabs
  resultset:
    next-tab: 'tab'
    prev-tab: 'shift+tab'
    line-start: '0'
    line-end: '$'
    go-top: 'g'
    go-bottom: 'G'
```

Or for SQLite:

```{ .yaml .copy } 
database:
  - name: "prod"
    db: "path/to/file.sqlite3"
    driver: "sqlite"
```

Only the `host`, `ssl`, and `schema` fields are optional. `host` defaults to `127.0.0.1`, `ssl` defaults to `disable`. The `schema` field is only applicable to PostgreSQL and Oracle; if omitted, all accessible schemas are shown.

### Connection Profiles

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/assets/tutorials/images/dblab-connect.png){ width="700" : .center }

dblab supports saving and reusing database connection profiles. When you successfully connect to a database, you can store the connection parameters as a named profile using the `--save-as` flag. Both the database password and the SSH tunnel password (when using SSH connections) are stored securely in your operating system's keyring (e.g., GNOME Keyring, macOS Keychain, or Windows Credential Manager) rather than in plain text.

#### Saving a profile

Use the `--save-as` flag with any connection to save it as a named profile:

```{ .sh .copy }
dblab --host localhost --user myuser --db users --pass password --ssl disable --port 5432 --driver postgres --limit 50 --save-as myprofile
```

The connection parameters are saved to `$XDG_CONFIG_HOME/dblab/dblab.json` (excluding passwords), while the database password and SSH password (if provided) are stored in the OS keyring.

#### Using saved profiles

Use the `connect` command to launch an interactive menu that lists all saved profiles:

```{ .sh .copy }
dblab connect
```

This opens a TUI selector where you can:

- Browse saved database profiles
- Press <kbd>Enter</kbd> to connect to the selected profile
- Press <kbd>Ctrl+D</kbd> to delete a profile
- Press <kbd>Ctrl+C</kbd> to quit

The password is automatically retrieved from the OS keyring when connecting.

#### Profile storage format

Profiles are stored in `$XDG_CONFIG_HOME/dblab/dblab.json`:

```{ .json .copy }
{
  "profiles": {
    "myprofile": {
      "host": "localhost",
      "port": "5432",
      "db": "users",
      "user": "postgres",
      "schema": "public",
      "driver": "postgres"
    }
  }
}
```

Sensitive fields (database password, SSH password, and SSL password) are never written to the configuration file. They are stored exclusively in the OS keyring and retrieved automatically when you connect using a saved profile.

### Themes

dblab includes several built-in color themes to match your terminal aesthetic. You can set the theme using the `--theme` command-line flag or by specifying `theme` in your `.dblab.yaml` configuration file.

```{ .sh .copy }
dblab --theme tokyonight --db users --user postgres
```

Available themes:

* `cyberpunk` (default)
* `catppuccin`
* `tokyonight`
* `gruvbox`
* `nord`
* `dracula`
* `monokai`
* `onedark`

#### Cyberpunk (Default)
![Cyberpunk](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/theme-cyberpunk.png){ width="700" : .center }

#### Catppuccin
![Catppuccin](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/theme-catppuccin.png){ width="700" : .center }

#### Tokyo Night
![Tokyo Night](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/theme-tokyonight.png){ width="700" : .center }

#### Gruvbox
![Gruvbox](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/theme-gruvbox.png){ width="700" : .center }

#### Nord
![Nord](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/theme-nord.png){ width="700" : .center }

#### Dracula
![Dracula](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/theme-dracula.png){ width="700" : .center }

#### Monokai
![Monokai](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/theme-monokai.png){ width="700" : .center }

#### One Dark
![One Dark](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/theme-onedark.png){ width="700" : .center }

## Navigation

The UI is split into three panels: the **sidebar tree** on the left, the **query editor** on the top right, and the **result set** panel below it. Move focus between them with <kbd>Ctrl+H</kbd>, <kbd>Ctrl+J</kbd>, <kbd>Ctrl+K</kbd> and <kbd>Ctrl+L</kbd>.

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/assets/tutorials/images/full-ui.png){ width="700" : .center }

Every key binding on this page is the default. All of them can be replaced through the `.dblab.yaml` configuration file — there are no flags for it — so if you've customized a binding, substitute yours for the default shown here. See [Key bindings configuration](#key-bindings-configuration).

### Panels and the sidebar tree

dblab connects to a single database (the `--db` flag is mandatory) and displays its catalog as a tree in the sidebar. For PostgreSQL and Oracle, the tree shows the database, its schemas, and the tables under each schema. For MySQL, SQLite, and SQL Server, the tree shows the database and its tables directly. If the `--schema` flag is provided for PostgreSQL or Oracle, only that schema is shown; otherwise, all accessible schemas are listed.

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/tree-view.png){ width="700" : .center }

Navigate the tree with <kbd>Up</kbd> and <kbd>Down</kbd> (or <kbd>k</kbd> and <kbd>j</kbd>), and press <kbd>Enter</kbd> on a table to load its rows into the result set panel. Jump straight to the first or last visible node with <kbd>alt+k</kbd> and <kbd>alt+j</kbd> (`keybindings.sidebar.go-top` and `keybindings.sidebar.go-bottom`), and scroll the tree sideways with <kbd>h</kbd> and <kbd>l</kbd> when a name is wider than the panel.

Press <kbd>/</kbd> to search the tree by name and <kbd>Esc</kbd> to leave the search. While a search is active every character you type — including <kbd>h</kbd> and <kbd>l</kbd> — goes to the search box instead of scrolling the tree.

### Result sets

Selecting a table populates the result set panel, which has one tab per view of the table. Press <kbd>tab</kbd> and <kbd>shift+tab</kbd> to move between them:

- **Data** — the rows of the table, or the result of the query you executed
- **Columns** — the schema of the table
- **Indexes** — the indexes on the table
- **Constraints** — the constraints on the table

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/rows-view.png){ width="700" : .center }
![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/structure-view.png){ width="700" : .center }
![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/indexes-view.png){ width="700" : .center }
![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/constraints-view.png){ width="700" : .center }

Move around a result set with the arrow keys or <kbd>h</kbd>/<kbd>j</kbd>/<kbd>k</kbd>/<kbd>l</kbd>. The selected cell is highlighted so you can see where you are; press <kbd>Enter</kbd> on a cell to copy its content.

Table columns have a bounded width to keep the grid compact and readable. To inspect large multiline text or JSON documents stored in a cell without truncation, run a single-column query ending with the `| text` or `| json` suffix to view it in a scrollable text panel (see [Cell inspection](#cell-inspection-text-and-json)).

!!! note

    There are no pagination controls — they proved too slow to page through a table effectively. To work through a large table, write a `SELECT` with explicit `OFFSET` and `LIMIT` instead.

### Active schema

The right-hand side of the status bar shows the schema the session is currently using, as `active schema: <name>`. On startup that's whatever schema you pinned — via `--schema`, the `schema` field in `.dblab.yaml`, or the `search_path` query parameter of a PostgreSQL connection URL — or the session default (`current_schema()` on PostgreSQL, `SYS_CONTEXT('USERENV', 'CURRENT_SCHEMA')` on Oracle) when you pinned none.

!!! note

    If you pinned a schema, that's the schema for the whole session and the picker below is disabled: <kbd>ctrl+s</kbd> does nothing. Omit the schema to be able to switch it from the app.

Press <kbd>ctrl+s</kbd> (`schemas`) from any panel to open the schema picker, a filterable list of the schemas the connected user can see. Type to narrow the list, press <kbd>Enter</kbd> to make the highlighted schema the active one, or press <kbd>Esc</kbd> to close the picker without changing anything. Focus returns to the query editor either way.

Switching the active schema changes the database session — `set search_path` on PostgreSQL, `ALTER SESSION SET CURRENT_SCHEMA` on Oracle — so unqualified table names in the queries you execute resolve against the new schema. The sidebar tree is left as it is: it keeps listing the schemas it was built with, and selecting a table there still reads that table's own schema, so browsing the catalog is unaffected.

!!! note

    The schema picker is only available for PostgreSQL and Oracle, the two drivers where dblab tracks an active schema. On MySQL, SQLite and SQL Server <kbd>ctrl+s</kbd> does nothing and the status bar has no schema segment.

### Full-screen mode

Focus the query editor or the result set panel and press <kbd>alt+f</kbd> (`fullscreen`) to expand it to fill the entire terminal, hiding the title, status bar and the other panels. Press <kbd>Esc</kbd> to return to the split layout. Full-screen mode is also left automatically if you navigate focus away from the editor or result set panel — it isn't available for the sidebar tree.

## Query editor

### Modes

The query editor uses **normal** and **insert** modes, similar to Vim. When you focus the editor it starts in **normal** mode. Press <kbd>i</kbd> to enter insert mode and type or edit SQL; press <kbd>Escape</kbd> to return to normal mode. You can also enter insert mode with <kbd>a</kbd> (after the cursor), <kbd>A</kbd> (at the end of the line), <kbd>I</kbd> (at the first non-blank character), <kbd>o</kbd> (open a new line below) or <kbd>O</kbd> (open a new line above) — `editor.append`, `editor.append-line-end`, `editor.insert-line-start`, `editor.open-line-below` and `editor.open-line-above`.

Cursor movement depends on the mode: in insert mode use the arrow keys, in normal mode use <kbd>h</kbd>, <kbd>j</kbd>, <kbd>k</kbd> and <kbd>l</kbd>.

The status bar's left-hand badge shows which panel is focused rather than the editor's current mode; the editor itself still shows `-- NORMAL --` / `-- INSERT --` in its own status line.

### Editing and motions

In normal mode:

- <kbd>dd</kbd> deletes the current line, <kbd>yy</kbd> yanks it into an internal register, and <kbd>p</kbd> pastes the yanked or deleted line after the current line
- <kbd>x</kbd> deletes the character under the cursor
- <kbd>w</kbd>, <kbd>e</kbd> and <kbd>b</kbd> move forward a word, to the end of a word and backward a word (`keybindings.editor.word-forward`, `keybindings.editor.word-end` and `keybindings.editor.word-backward`)
- <kbd>0</kbd> and <kbd>$</kbd> move to the beginning and end of the current line (`keybindings.editor.line-start` and `keybindings.editor.line-end`)
- <kbd>g</kbd> and <kbd>G</kbd> jump to the first and last line of the buffer (`keybindings.editor.go-top` and `keybindings.editor.go-bottom`)
- <kbd>u</kbd> undoes the last change and <kbd>U</kbd> redoes it (`keybindings.editor.undo` and `keybindings.editor.redo`)
- <kbd>v</kbd> / <kbd>V</kbd> enter visual / visual-line mode to select text, and <kbd>/</kbd> / <kbd>?</kbd> search the buffer forward / backward (<kbd>n</kbd> / <kbd>N</kbd> repeat the last search)
- <kbd>Ctrl+D</kbd> / <kbd>Ctrl+U</kbd> scroll the view down / up by half a page

This is a full Vim emulation, so plenty of other standard commands (text objects, `J`, `~`, `r`, registers, and so on) work as well; the list above only covers what shows up in `keybindings.editor`.

The cursor motions, the mode switches and the execute shortcuts are all configurable under `keybindings.editor`; the line-oriented commands (<kbd>dd</kbd>, <kbd>yy</kbd>, <kbd>p</kbd>, <kbd>x</kbd>), visual mode, search and <kbd>Ctrl+D</kbd> / <kbd>Ctrl+U</kbd> are fixed.

### Executing queries

Press <kbd>ctrl+e</kbd> to execute the contents of the editor (`keybindings.editor.execute-query`). Whitespace-only queries are ignored.

Press <kbd>ctrl+r</kbd> to execute only the query on the current cursor line (`keybindings.editor.execute-single-query`), leaving the other statements in the editor untouched. Both bindings work from either mode.

#### Multiple statements

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/assets/tutorials/images/dblab-multi-query.png){ width="700" : .center }

You can write multiple SQL statements separated by semicolons (`;`) and execute them all at once with <kbd>ctrl+e</kbd>:

```{ .sql .copy }
SELECT * FROM users; SELECT * FROM orders; SELECT count(*) FROM products;
```

The statements run concurrently and each result is displayed in its own tab ("query #1", "query #2", and so on) — three tabs, for the example above. If a statement fails, its tab shows the error message while the successful ones still show their results. A maximum of 5 statements can be executed per batch.

While a batch is running, press <kbd>Ctrl+c</kbd> to cancel it; press <kbd>Ctrl+c</kbd> again to quit dblab.

#### Cell inspection (`| text` and `| json`)

Table cell widths are capped to keep tabular views clean and readable. When working with long text fields (such as logs, error messages, descriptions, markdown, or HTML/XML) or JSON columns, viewing them in table cells can be cumbersome or truncated.

dblab provides two query suffixes that direct single-column query results into a dedicated scrollable text panel instead of a table grid:

- **`| text`**: Renders the raw text value directly in a text panel.
- **`| json`**: Pretty-prints (indents) and syntax-highlights JSON data using Chroma in a text panel.

##### Examples

Inspect a text column:

```{ .sql .copy }
SELECT description FROM products WHERE id = 42 | text;
```

Inspect and pretty-print a JSON column:

```{ .sql .copy }
SELECT config FROM settings WHERE id = 1 | json;
```

##### Requirements and behavior

- **Exactly 1 column**: The `SELECT` query must return exactly one column. If multiple columns are selected, an error is displayed informing you that the plain text or JSON view requires exactly 1 column.
- **Valid JSON for `| json`**: For the `| json` suffix, the returned column must contain valid JSON.
- **Suffix stripping**: The `| text` or `| json` suffix is automatically stripped before sending the query to the database, ensuring compatibility across all supported database engines (PostgreSQL, MySQL, SQLite, Oracle, and SQL Server). The full query with suffix is preserved in your query history so you can easily rerun it.
- **Multi-query batches**: You can combine standard table queries and cell inspection queries within the same batch:
  ```{ .sql .copy }
  SELECT * FROM users LIMIT 10; SELECT metadata FROM users WHERE id = 1 | json; SELECT bio FROM profiles WHERE id = 1 | text;
  ```
  Each statement runs concurrently and displays its result in its own tab according to its format (table or text panel).
- **Navigation**: Inside the text panel, you can scroll vertically using the standard result set navigation keys (<kbd>k</kbd>/<kbd>j</kbd> or arrow keys) or sideways (<kbd>h</kbd>/<kbd>l</kbd>, <kbd>0</kbd>, <kbd>$</kbd>).

### Query history

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/assets/tutorials/images/query-history.png){ width="400" : .center }

dblab automatically saves every executed query to a local history file (`$XDG_CONFIG_HOME/dblab/dblab.gob`). Press <kbd>alt+h</kbd> to open the query history view, which displays past queries sorted newest-first in a filterable list. Use the built-in search to narrow results, press <kbd>Enter</kbd> to load the selected query back into the editor, or press <kbd>Esc</kbd> to return without selecting anything.

## Help modal

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/screenshots/dblab-help-modal.png){ width="700" : .center }

Press <kbd>?</kbd> at any time to open the help modal, which displays all available key bindings in a centered overlay. Press <kbd>Esc</kbd> to dismiss it; focus returns to the query editor.

## Key bindings

These are the defaults; see [Key bindings configuration](#key-bindings-configuration) to change them. The **Config field** column gives the `.dblab.yaml` key for the bindings that can be customized — the rest are fixed.

### Panel navigation

| Key | Description | Config field |
|-----|-------------|--------------|
| <kbd>Ctrl+H</kbd> | Toggle to the panel on the left | `navigation.left` |
| <kbd>Ctrl+J</kbd> | Toggle to the panel below | `navigation.down` |
| <kbd>Ctrl+K</kbd> | Toggle to the panel above | `navigation.up` |
| <kbd>Ctrl+L</kbd> | Toggle to the panel on the right | `navigation.right` |

### Query editor (both modes)

| Key | Description | Config field |
|-----|-------------|--------------|
| <kbd>ctrl+e</kbd> | Execute the contents of the editor | `editor.execute-query` |
| <kbd>ctrl+r</kbd> | Execute only the query on the current cursor line | `editor.execute-single-query` |
| <kbd>ctrl+w</kbd> | Save the editor content to a SQL script file | `editor.save` |
| <kbd>ctrl+o</kbd> | Open a SQL script file in the editor | `editor.open` |

### Query editor (normal mode)

| Key | Description | Config field |
|-----|-------------|--------------|
| <kbd>i</kbd> | Enter insert mode before the cursor | `editor.insert` |
| <kbd>a</kbd> | Enter insert mode after the cursor | `editor.append` |
| <kbd>A</kbd> | Enter insert mode at the end of the line | `editor.append-line-end` |
| <kbd>I</kbd> | Enter insert mode at the first non-blank character | `editor.insert-line-start` |
| <kbd>o</kbd> | Open a new line below and enter insert mode | `editor.open-line-below` |
| <kbd>O</kbd> | Open a new line above and enter insert mode | `editor.open-line-above` |
| <kbd>h</kbd> <kbd>j</kbd> <kbd>k</kbd> <kbd>l</kbd> | Move the cursor left, down, up, right | `editor.left` / `editor.down` / `editor.up` / `editor.right` |
| <kbd>w</kbd> / <kbd>e</kbd> / <kbd>b</kbd> | Move forward a word / to the end of a word / back a word | `editor.word-forward` / `editor.word-end` / `editor.word-backward` |
| <kbd>dd</kbd> | Delete the current line | — |
| <kbd>yy</kbd> | Yank the current line | — |
| <kbd>p</kbd> | Paste the yanked or deleted line after the current line | — |
| <kbd>x</kbd> | Delete the character under the cursor | — |
| <kbd>0</kbd> / <kbd>$</kbd> | Move to the start / end of the current line | `editor.line-start` / `editor.line-end` |
| <kbd>g</kbd> / <kbd>G</kbd> | Jump to the first / last line of the buffer | `editor.go-top` / `editor.go-bottom` |
| <kbd>u</kbd> | Undo the last change | `editor.undo` |
| <kbd>U</kbd> | Redo the last undone change | `editor.redo` |
| <kbd>v</kbd> / <kbd>V</kbd> | Enter visual / visual-line mode | — |
| <kbd>/</kbd> / <kbd>?</kbd> | Search the buffer forward / backward | — |
| <kbd>n</kbd> / <kbd>N</kbd> | Repeat the last search, forward / backward | — |
| <kbd>Ctrl+D</kbd> / <kbd>Ctrl+U</kbd> | Scroll the view down / up by half a page | — |

### Query editor (insert mode)

| Key | Description | Config field |
|-----|-------------|--------------|
| <kbd>Escape</kbd> | Return to normal mode | `editor.normal` |
| <kbd>Arrow keys</kbd> | Move the cursor | — |

### Sidebar tree

| Key | Description | Config field |
|-----|-------------|--------------|
| <kbd>Arrow Up</kbd> / <kbd>k</kbd> | Move up the tree | — |
| <kbd>Arrow Down</kbd> / <kbd>j</kbd> | Move down the tree | — |
| <kbd>alt+k</kbd> | Jump to the first visible node | `sidebar.go-top` |
| <kbd>alt+j</kbd> | Jump to the last visible node | `sidebar.go-bottom` |
| <kbd>h</kbd> / <kbd>l</kbd> | Scroll the tree left / right | — |
| <kbd>/</kbd> | Search the tree by name | — |
| <kbd>Esc</kbd> | Leave the search | — |
| <kbd>Enter</kbd> | List all rows of the selected table and display its structure | — |

### Result set panel

Applies to all tabs of the result set panel.

| Key | Description | Config field |
|-----|-------------|--------------|
| <kbd>tab</kbd> / <kbd>shift+tab</kbd> | Navigate to the next / previous metadata tab | `resultset.next-tab` / `resultset.prev-tab` |
| <kbd>Arrow Up</kbd> / <kbd>k</kbd> | Navigate the table upward | — |
| <kbd>Arrow Down</kbd> / <kbd>j</kbd> | Navigate the table downward | — |
| <kbd>Arrow Left</kbd> / <kbd>h</kbd> | Navigate the table to the left | — |
| <kbd>Arrow Right</kbd> / <kbd>l</kbd> | Navigate the table to the right | — |
| <kbd>g</kbd> / <kbd>G</kbd> | Move to the top / bottom of the dataset | — |
| <kbd>0</kbd> / <kbd>$</kbd> | Move to the left / right edge of the row | `resultset.line-start` / `resultset.line-end` |
| <kbd>Enter</kbd> | Copy the content of the selected cell | — |


### Global

| Key | Description | Config field |
|-----|-------------|--------------|
| <kbd>Alt+h</kbd>  | Open the query history view | `history` |
| <kbd>Alt+f</kbd> | Expand the focused query editor or result set panel to full screen | `fullscreen` |
| <kbd>Ctrl+s</kbd> | Open the schema picker to change the active schema (PostgreSQL and Oracle, when no schema was pinned at startup) | `schemas` |
| <kbd>?</kbd> | Open the help modal showing all key bindings | `help` |
| <kbd>Esc</kbd> | Dismiss the help modal, the query history or the schema picker, exit full-screen mode (or return to normal mode in the query editor) | — |
| <kbd>Ctrl+c</kbd> | Cancel running queries if any; otherwise quit the application | `quit` |
