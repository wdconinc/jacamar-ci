# Copyright 2013-2020 Lawrence Livermore National Security, LLC and other
# Spack Project Developers. See the top-level COPYRIGHT file for details.
#
# SPDX-License-Identifier: (Apache-2.0 OR MIT)

import os
import re
from spack import *

class GitlabRunner(MakefilePackage):
    """GitLab Runner is the open source project that is used to run your CI/CD jobs and send the results back to GitLab."""

    homepage = "https://gitlab.com/gitlab-org/gitlab-runner"
    url      = "https://gitlab.com/gitlab-org/gitlab-runner/-/archive/v13.2.1/gitlab-runner-v13.2.1.tar.gz"

    maintainers = ['paulbry']
    executables = ['gitlab-runner']

    version('13.8.0', sha256='0b573176b26a025a6ac0bbb91cbeb77ce544597b76a5ee53cadae717b66100c9')
    version('13.7.0', sha256='543d7849d887fcfdabb22ef768e720d34d558fbc0c73860849ceb042b3927b50')
    version('13.6.0', sha256='ae40744bb94f59ef91ec81ca79d79cd126daab865f8a342d1116075f263d7f29')

    depends_on('go@1.15:', type=('build'))
    depends_on('go-gox', type=('build'))
    depends_on('git', type=('run'))
    depends_on('tar', type=('run'))
    
    variant('jacamar', default=False, description='Support for Jacamar custom executor driver.')
    patch('jacamar_b4cde22ee.patch', when='+jacamar',
          sha256='395c4a2f157f6a791bce44110fb80aae12b343da088f46664eaffee0a70f8d6d')
    
    variant('federation', default=False, description='Support for the ECP Federated runner registration process.')
    patch('federation_b4abe98c0.patch', when='+federation',
          sha256='9681aac2680f37ae30977359c7a74805b476dfa2430799f6f23f9fbbdb0a5a5e')

    @classmethod
    def determine_spec_details(cls, prefix, exes_in_prefix):
        exe_to_path = dict(
            (os.path.basename(p), p) for p in exes_in_prefix
        )
        if 'gitlab-runner' not in exe_to_path:
            return None

        runner = spack.util.executable.Executable(exe_to_path['gitlab-runner'])
        output = runner('--version', output=str)
        if output:
            match = re.search(r'Version:\s*(\S+)', output)
            if match:
                version_str = match.group(1)
                return Spec('gitlab-runner@{0}'.format(version_str))

    def build(self, spec, prefix):
        env['GOPATH'] = '{0}/go-path'.format(self.stage.source_path)
        mkdir(env['GOPATH'])
        make('runner-bin-host', 'VERSION={0}'.format(spec.version))
    
    def install(self, spec, prefix):
        mkdirp(prefix.bin)
        cp = which("cp")
        cp('-f', 'out/binaries/gitlab-runner', prefix.bin)

    def test(self):
        """ Perform smoke test on the installation."""
        self.run_test('gitlab-runner', ['--version'], [], status=0,
                      installed=True, purpose="test installation of GitLab-Runner",
                      skip_missing=False, work_dir='.')
