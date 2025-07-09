import os.path
import subprocess

from distutils.spawn import find_executable
from pavilion import expression_functions


class ConfigToBase64(expression_functions.FunctionPlugin):
    """Load a config file an return it's base64 equivalent."""

    def __init__(self):
        """Setup plugin"""

        super().__init__(
            name="config_base64",
            arg_specs=(str,)
        )
        self.app=find_executable('config2base64')
        if self.app is None:
            self.app='/opt/jacamar/bin/config2base64'

    def config_base64(self, config_file):
        name = subprocess.check_output([self.app, os.path.expandvars(config_file)])
        return name.strip().decode('UTF-8')
