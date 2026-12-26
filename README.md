# beetdrop

tiny beet library importer

## Features

- watches incoming directories and allows you to import them
- on difficult imports, you can supply a MusicBrainz ID on a directory
- ... or run as is, without any tagging
- optionally, mount your beet library to see what's been recently imported
- optionally, auto import once directories land (you might want to set a longer debounce)

## Flags

```
Usage of ./beetdrop:
  -addr string
    	address to listen on (default "0.0.0.0:8080")
  -auto
    	auto-queue imports when directories settle
  -db string
    	path to the beets library database for read-only library search (optional)
  -debounce duration
    	how long a directory must stay quiet before it is ready (default 5s)
  -watch string
    	path watched for incoming directories (default "/watch")
```
