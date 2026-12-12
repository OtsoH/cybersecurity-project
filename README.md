# Notes app with OWASP Top 10 flaws

A small notes app for a cybersecurity course project. Users can register, log in, write, search, read and delete notes. Go and SQLite backend, React and TypeScript frontend. The backend contains five flaws from the OWASP Top 10 (2021), each with its fix commented out right below it.

## Flaws

Search the backend for FLAW 1 to FLAW 5. The matching FIX comment is right below each one.

1. A01 Broken Access Control (backend/notes.go, handleGetNote): any logged-in user can read any note by changing the id in the URL. Fix: also check the owner.
2. A02 Cryptographic Failures (backend/auth.go, hashPassword and checkPassword): passwords are stored as unsalted MD5. Fix: bcrypt.
3. A03 Injection (backend/notes.go, handleListNotes): the search text is pasted into SQL, so searching ' OR 1=1 -- returns every user's notes. Fix: parameterized query.
4. A07 Identification and Authentication Failures (backend/auth.go, handleLogout): logout only clears the cookie, so a copied session token keeps working. Fix: delete the session on the server.
5. A09 Security Logging and Monitoring Failures (backend/auth.go, handleLogin): logins are not logged. Fix: log each attempt with time, username and IP, never the password.

## Install

You need Go 1.22+ and Node.js 20+. The sqlite3 command-line tool is optional (only used to inspect the database). Go fetches its libraries on the first run, and no C compiler is needed.

Windows (open a new terminal afterwards):

```
winget install GoLang.Go OpenJS.NodeJS.LTS SQLite.SQLite
```

macOS (with Homebrew):

```
brew install go node sqlite
```

Linux: distro Go packages are often older than 1.22, so get the tarball from https://go.dev/dl:

```
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.XX.X.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile && source ~/.profile
```

Get Node.js 20+ from https://nodejs.org or your distro, and sqlite3 with sudo apt install sqlite3 on Debian or Ubuntu. Check with go version and node -v.

## Run

On every OS, from the repository root:

```
cd frontend
npm install
npm run build
cd ../backend
go run .
```

Open http://localhost:8080. The database (backend/notes.db) is created on first start and has no users until you register. To reset, stop the server and delete the file.

For frontend development, run npm run dev in frontend/ alongside the backend and open http://localhost:5173.

## Applying a fix

Comment out the FLAW lines and uncomment the FIX lines below them (for flaws 4 and 5, only uncomment), then restart the server. Fixes work alone or all together.

After fix 2, delete backend/notes.db and register again, because old MD5 passwords won't verify with bcrypt.
