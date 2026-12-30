# beetdrop

tiny beet library importer

## Features

- polls incoming directories on an interval and lets you import them manually
- hide/unhide directories to permanently ignore them
- on difficult imports, you can supply a MusicBrainz ID on a directory
- ... or run as is, without any tagging
- optionally, mount your beet library to see what's been recently imported

## Flags

```
Usage of ./beetdrop:
  -addr string
    	address to listen on (default "0.0.0.0:8080")
  -db string
    	path to the beets library database for read-only library search (optional)
  -poll duration
    	how often to rescan the watch directory for the live list (default 30s)
  -watch string
    	path watched for incoming directories (default "/watch")
```

## Notes

- If you use beets both locally and with beetdrop packaged in a container, keep in mind the potential version drift.
- Directories mounted inside the container should match what's in beets `config.yaml`,
    same with `BEETSDIR`.
- There is no user management and no authentication. Use forward auth or the various
    authentication proxies.

## TODO

- Fix empty directory post-import
- UI font sizing a bit janky still
