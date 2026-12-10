# MD Present

MD Present is a Reveal JS based Markdown presenter written in Go. I essentially made it after getting frustrated with different presentation software on Linux.

All of my default presets are built-in. Feel free to modify it to your liking.

## How it works

On launch, MD Present either runs out of the directory you're in while you start it or you can specify one with the --dir flag.

Since writing HTML for a presentation is a pain, my opinionated self decided to go with Markdown.

The `/web/` dir allows you to render .md files within Reveal, so that makes it portable without having to spin up a new Reveal JS instance for every presentation you have to create. By default it is orientated to go for a `slides.md` file in the launch or custom directory, but you can name it anything and use the file flag to have the log pointer point to that file.

Just launching md present will start it and make the current directory available within it:

```sh
mdpresent
```

For instance, to make presentation .md files available in MD Present, which reside in `/home/me/presentations`:

```sh
mdpresent --dir /home/me/presentations
```

Or for relative directories:

```sh
mdpresent --dir subfolder
```

\^ Will make `./subfolder` available in mdpresent.

If you want to change the filename of the console link (which allows you to Ctrl + Click to open in most terminal applications):

```sh
mdpresent --file filename.md
```

To change the listening address and port, you can use the host and port flags:

```sh
mdpresent --host ip_or_hostname --port port_num
```

Replace `ip_or_hostname` or `port` with your preferred listening address or port number. Keep in mind if you change this so it's available for everyone, everyone will be able to navigate to your files.

### Local Files

Any files in the dir you launch or specify for MD Present, will be available at /lf. So for instance, if you have an image.jpg in the directory and want to bring in the presentation, and resize its width to 300px, you can do so like:

```md
<img src="/lf/image.jpg" width="300">
```
