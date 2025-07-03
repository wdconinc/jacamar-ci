from pathlib import Path
import pwd

from pavilion import expression_functions


class Home(expression_functions.FunctionPlugin):
    """Obtain the target user's home directory."""

    def __init__(self):
        super().__init__(
            name="home",
            arg_specs=(str,)
        )

    @staticmethod
    def home(user):
        if user == "_current":
            return Path.home()
        return pwd.getpwnam(user).pw_dir
