# Console screenshots

The screenshots show the soseek 0.6.0 console with sample data from the repository's [development server](../../../web/README.md#work-on-it). The service runs against invented upstreams on the loopback interface. The names, tasks and dollar amounts are examples.

| Image prefix | Page |
| --- | --- |
| `log` | Search, reading and answer history |
| `settings` | Service status, people and preferences |
| `spending` | Thirty days of usage and the breakdown by service |

The files use `en` or `zh-cn` for the console language and `light` or `dark` for the theme. The two themes show the same sample data within each language.

## Refresh the screenshots

1. Build and start the demonstration from the repository root.

   ```sh
   ./scripts/build-web.sh
   go run ./internal/devserver -delay 0
   ```

2. Open the loopback console address printed by the server and sign in using its temporary demo token. After signing in, use **Settings** to select the language and theme.
3. For **Log**, run a few searches, page reads and answers through the same demo console. These screenshots use examples about SQLite, Python and web development, alongside the password-policy question from the project film. Start with the newest entries so a reader can see several kinds of tasks without scrolling.
4. For **Spending**, leave **30 days** selected. Keep the provider rows and the large drops in view. For **Settings**, capture the service and member lists with the individual entries collapsed.
5. Capture at 1380 CSS pixels wide. Crop below a complete row or section, then export WebP. Use the same crop for light and dark. Check that the text stays legible at the width of the GitHub README.

Capture only the demo console. Its history and spending are separate from the local client profile and from any team server.
