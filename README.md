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
