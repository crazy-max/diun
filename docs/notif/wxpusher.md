# WxPusher notifications

Use a [WxPusher personal push token (SPT)](https://wxpusher.zjiecode.com/docs/spt.html?utm_source=diun&utm_medium=integration&utm_campaign=diun-spt&utm_content=guide-spt#get)
to send plain text image events to one recipient. Store the token in a file
readable by Diun and mount it read-only.

## Configuration

!!! example "File"
    ```yaml
    notif:
      wxpusher:
        tokenFile: /run/secrets/wxpusher_spt
        timeout: 10s
    ```

| Name           | Default      | Description |
|----------------|--------------|-------------|
| `tokenFile`    |              | File containing only the SPT, [without a trailing newline](../faq.md#secrets-loaded-from-files-and-trailing-newlines). |
| `token`        |              | Personal token. Takes precedence over `tokenFile`. |
| `timeout`      | `10s`        | Positive HTTP request timeout. |
| `templateBody` | See below    | Plain text [notification template](../faq.md#notification-template). |

!!! abstract "Environment variables"
    * `DIUN_NOTIF_WXPUSHER_TOKENFILE`
    * `DIUN_NOTIF_WXPUSHER_TOKEN`
    * `DIUN_NOTIF_WXPUSHER_TIMEOUT`
    * `DIUN_NOTIF_WXPUSHER_TEMPLATEBODY`

### Default `templateBody`

```
Diun image event: {{ .Entry.Status }}
```

For an updated image the default message reads `Diun image event: update`.
To identify a deployment without exposing registry names, use a fixed label
such as `Home NAS: {{ .Entry.Status }}`. WxPusher receives the rendered text,
so review any extra fields before enabling the notifier.

A successful request means WxPusher accepted the message for the recipient.
Check the receiving device separately to confirm delivery.
