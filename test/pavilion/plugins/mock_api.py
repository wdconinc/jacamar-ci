import os.path
import subprocess

from pavilion import commands


class MockAPI(commands.Command):
    """ Mock GitLab API """

    def __init__(self):
        super().__init__(
            name='mock-api',
            description='Mock GitLab API',
            aliases=['api'])

        self.out = open(os.path.expandvars("/tmp/jwks.out"), 'w')
        self.script = os.path.expandvars("$CI_PROJECT_DIR/tools/mock-gl-api/gl-api.py")

    def run(self, pav_cfg, args):
        """Run the show command's chosen sub-command."""

        return self._start_server(pav_cfg)

    def _start_server(self, pav_cfg):
        subprocess.Popen(
            ['nohup', 'python3', '-u', self.script],
            stdout=self.out,
            stderr=self.out,
        )
