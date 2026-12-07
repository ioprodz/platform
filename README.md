# IOProdz

requirements: [Golang](https://go.dev/dl/), [Make](https://www.gnu.org/software/make/)

### 🦺 install dev tools

```
sh .tooling/devtools.sh
```

### Setup config

```
cp .env.example .env
# Open .env in editor and setup the values
```

### 👷🏽 run for dev

```
make dev
// or run tests
make test
```

### 🏗️ build and 🚜 run for prod

```
make build && ./ioprodz

```

### ioprodz account

Sign in with the ioprodz account at `/auth/ioprodz`; `/security` manages its
sign-in methods and sessions (`/auth/ioprodz?next=/security` signs in again
and comes back). The apps of an account are listed on the deploy app's launch
pad, https://xdriven.dev/launch (`portal.LaunchPadUrl`): `/portal` and the
sign-in redirect there.
