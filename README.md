# Gator

Gator is a command-line application written in Go. In order to use Gator you will need to install both the Go language / tool-chain AND PostgreSQL.

*Installation links for the two prerequisites*
[PostgreSQL](https://www.postgresql.org/download/)
[Go](https://go.dev/doc/install)

Once Go and PostgreSQL are installed you can run this command to install Gator: `go install github.com/oeliteo/gator@latest`.

Once installed, Before running Gator ensure that you create a file named `.gatorconfig.json`.
On MacOS / Linux you can place it in the home directory as follows: `~/.gatorconfig.json`.
On Windows you can place it in the home directory as well: `%USERPROFILE%\.gatorconfig.json`.

This config file requires a database url.

Here is an example of what it should look like:
```JSON
{
    "db_url":"postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```
Creating the database:

1. Start the PostgreSQL service. (Method depends on OS)
2. Connect to the database using `psql -U [username]` note: username can be configured in PostgreSQL. a sane default is 'postgres'
3. Create the database: `CREATE DATABASE gator;`

Once the database is created you can then provide it with your database connection url inside of `.gatorconfig.json`. The example above will not work. You must set up a username and password for your instance.

## What is Gator?

Gator is a blog aggregator hence the name. It can collect RSSFeeds from provided RSS channels and store them inside of a database for later use.
Users can follow these RSSFeeds or unfollow if they decide they don't like one in particular.
Gator allows for easy viewing of different Feeds and different posts within a feed right inside the terminal. It provides a link, a title, description and a publication date.

### Usage

Getting started Here's a list of commands and how to use them.

- register: 
    `gator register <username>`
    Arguments: a username
    Description: Creates a new User in the database. and then makes them the new active user.

- login
    `gator login <username>`
    Arguments: a username
    Description: If the user exists inside of the database, makes them the active user.

- reset
    `gator reset`
    Arguments: none
    Description: A destructive development command that will remove all users and the feeds they follow. Functionally a fresh start.

- users
    `gator users`
    Arguments: none
    Description: Lists the names of all users stored in the database.

- agg
    `gator agg <time between requests>`
    Arguments: a time string e.g: 5s, 1m5s, 1h1m1s
    Description: Will continuously collect posts from feeds the current user follows every <time between requests>. Until interrupted with CTRL+C.

- addfeed
    `gator addfeed <name> <url>`
    Arguments: The name of the feed AND an RSSFeed URL.
    Description: Creates a feed inside the database, and then automatically follows it for the currently logged in user.

- feeds
    `gator feeds`
    Arguments: none
    Description: Lists all feeds that are stored inside the database.

- follow
    `gator follow <url>`
    Arguments: An RSSFeed URL.
    Description: Follows the given feed for the currently logged in user.

- following
    `gator following`
    Arguments: none
    Description: Lists all feeds the currently logged in user is following.

- unfollow
    `gator unfollow <url>`
    Arguments: An RSSFeed URL.
    Description: Unfollows the given feed for the currently logged in user.

- browse
    `gator browse <limit>`
    Arguments: Number of posts to show.
    Description: limit defaults to 2 if not provided. Browse lists the (limit) most recent posts from feeds the currently logged in user follows. Best used while `gator agg` is running, or has ran recently.
