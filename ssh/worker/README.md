# tui

This Worker serves the [SSH site](../README.md) at `tui.jacobcolvin.com` from a Cloudflare Container.

```mermaid
flowchart LR
    Spectrum["Spectrum, tcp/22"] --> Worker["Worker connect()"] --> Object["Durable Object connect()"] --> Container["Container, port 2222"]
```

The homelab repository owns the Spectrum application and the DNS record. That application depends on the name `tui`, so do not rename the Worker.

## Deploying

Each push to `main` that changes the server, the Worker, or the content of the site deploys the Worker. The `deploy` job in [ssh.yml](../../.github/workflows/ssh.yml) runs after the checks pass.

### Setup

Do these steps one time, before the first push. Run the commands in this directory.

1. Install the pinned Wrangler, and sign in:

   ```sh
   npm ci
   npx wrangler login
   ```

2. Create the host key and store it as a secret of the Worker. This step also creates the Worker:

   ```sh
   dir=$(mktemp -d)
   ssh-keygen -t ed25519 -N '' -C tui.jacobcolvin.com -f "$dir/key"
   npx wrangler secret put SSH_HOST_KEY < "$dir/key"
   ```

   Save `$dir/key` in a password manager, then delete the directory. Cloudflare does not show the value of a secret again, and visitors get a warning from their SSH client when the key changes.

3. Open the [account API tokens](https://dash.cloudflare.com/?to=/:account/settings/api-tokens) in the Cloudflare dashboard. Create a token with two policies:

   | Scope                    | Permission                |
   | ------------------------ | ------------------------- |
   | Specified Workers, `tui` | Individual Workers Editor |
   | Entire Account           | Containers Edit           |

4. Store the token and the account ID as secrets of the GitHub repository. Each command asks for the value:

   ```sh
   gh secret set CLOUDFLARE_API_TOKEN
   gh secret set CLOUDFLARE_ACCOUNT_ID
   ```

### Manual deploys

With a Docker engine and `npx wrangler login`, you can also deploy from this directory:

```sh
npm run deploy
```

## Updates

Deploys do not end open sessions. The Durable Object keeps its old code, and the container keeps its old image, for as long as connections are open. The object takes the new code after a pause without connections, which lasts about 10 seconds to a few minutes. The next visitor then starts a container from the new image.

The object waits at most 24 hours, which is the limit of `code_update_strategy`. Cloudflare can also restart the object earlier, such as for an update of its own runtime, and a restart ends the open sessions.

To replace the host key, create a new one as in the first deploy, but do not run `wrangler secret put`. That command deploys the Worker without `code_update_strategy`, so open sessions end after 5 minutes. Pass the key to a deploy instead:

```sh
printf 'SSH_HOST_KEY="%s"\n' "$(cat "$dir/key")" > "$dir/env"
npm run deploy -- --secrets-file "$dir/env"
```

The new key applies when the next container starts.

## Limits

| Limit                          | Value         | Set in                                            |
| ------------------------------ | ------------- | ------------------------------------------------- |
| New connections of one client  | 20 per minute | `ratelimits` in [wrangler.jsonc](wrangler.jsonc)  |
| Open connections of one client | 5             | [src/container.ts](src/container.ts)              |
| Open connections in total      | 40            | [src/container.ts](src/container.ts)              |
| Open sessions in total         | 20            | `-max-sessions` in [the Dockerfile](../Dockerfile) |
| Length of a connection         | 4 hours       | `-session-timeout` in [the server](../README.md)   |
| Idle time before a stop        | 10 minutes    | [src/container.ts](src/container.ts)              |

Each Cloudflare location counts the new connections on its own. All IPv6 addresses with the same first 64 bits count as one client. The Worker logs the address of every connection, because the app sees only the address of the Durable Object.

## Local development

`wrangler dev` runs the Worker and the container on this computer, and it listens on port 2223. It reads the host key from `.dev.vars`, which git ignores:

```sh
dir=$(mktemp -d)
ssh-keygen -q -t ed25519 -N '' -f "$dir/key"
printf 'SSH_HOST_KEY="%s"\n' "$(cat "$dir/key")" > .dev.vars
npm run dev
```

Connect from another terminal:

```sh
ssh -p 2223 127.0.0.1
```

Wrangler builds a `linux/amd64` image. On an ARM computer, the Docker engine must emulate that platform, as Docker Desktop does.
