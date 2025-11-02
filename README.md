Greetings!
This is a simple CLI program that needs Go and postgres installed!

To first install the dependencies of this project, first run: ``go install github.com/Raghart/Gator-Cli@latest?``
Once installed or build in your enviroment, some of the avaible commands are:
  - "login": Login with a user that is registered in the database. Usage: ``gator login <username>``
  - "register": Register a username to the database. Usage: ``gator register <username>``
	- "reset": Delete all the users from the database. Usage: ``gator reset``
	- "users": Print a list of all avaibles users, and indicate the user that is currently logged in. Usage: ``gator users``
	- "agg": Send requests to the feeds added to save posts in a infinite loop. Note: Use Ctrl + C to exit the loop. Usage: ``gator agg <time_between_reqs>``
	- "addfeed": Add a feed by entering the name of the feed and it's url. Usage: ``gator addfeed <feed name> <feed url>``
	- "feeds": Get a list of all the avaible feeds and the name of the users who posted them. Usage: ``gator feeds``
	- "follow": Follow a feed in the database by it's url. Usage: ``gator follow <url>``
	- "following": Prints a list of all the feeds that the current user is following. Usage: ``gator following``
	- "unfollow": Unfollow a feed in the database by it's url. Usage:``gator unfollow <url>``
	- "browse": Prints the recents posts of the feeds that the current user is following. Before using it, make sure to agg some post with ``gator agg``. Usage: ``gator browse <postNumber>``
