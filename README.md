# vk-music-bot-api (Go)

Go library extracted for VK music bot features.

## Packages

- `vkmusic`:
  - `NewClient(token, userAgent)`
  - `SearchTracks(ctx, query, limit)`
  - `GetAudioURL(ctx, trackID)`
  - `Recommendations(ctx, trackID, query, limit)`
- `tgauth`:
  - `ValidateInitData(initData, botToken)`

## Quick start

```go
cli, err := vkmusic.NewClient(os.Getenv("VK_TOKEN"), os.Getenv("VK_USER_AGENT"))
if err != nil {
    log.Fatal(err)
}
tracks, err := cli.SearchTracks(context.Background(), "Макс Корж", 5)
```

## Notes

- Uses direct VK API methods `audio.search` and `audio.getById`.
- Intended to be used as a library dependency in other services.
