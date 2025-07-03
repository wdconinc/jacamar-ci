import copy
import jwt as pyjwt
import os.path
from pathlib import Path
import pwd
import subprocess
import sys

from distutils.spawn import find_executable
from pavilion import commands
from pavilion import expression_functions


class Base64ToConfig(expression_functions.FunctionPlugin):
    """Decode an encoded configuration file to human readable."""

    def __init__(self):
        """Setup plugin"""

        super().__init__(
            name="base64_config",
            arg_specs=(str,),
        )
        self.app=find_executable('config2base64')
        if self.app is None:
            self.app='/opt/jacamar/bin/config2base64'

    def base64_config(self, encoded_cfg):
        name = subprocess.check_output([self.app, os.path.expandvars(encoded_cfg)])
        return name.strip().decode('UTF-8')
