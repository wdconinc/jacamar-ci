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

    version('13.5.0', sha256='765c1556ed9dd4c1b36f9946224c62f068b171e2c1581eeb8f71055327d8a274')
    version('13.4.0', sha256='40f5224437e66650a5b66ae6041abd5a3745b5edd865c70e8d04278830151ba2')
    version('13.2.1', sha256='98ab212244a6c11294c1fe4ca15ef37e6935f6056a30e51404cddf8e2f9f2655')
    version('13.2.0', sha256='da822db4761c8e18a424c6e58d2b9c8fc47bfcd03e72bff51b3e7ce239aee72f')

    depends_on('go@1.13:', type=('build'))
    depends_on('go-gox', type=('build'))
    depends_on('git', type=('run'))
    depends_on('tar', type=('run'))
    
    variant('jacamar', default=False, description='Support for Jacamar custom executor driver.')
    patch('jacamar_3c47631ae.patch', when='+jacamar',
          sha256='4e19aae04b0231f4591bd78f84f5f9280b24915e1a3f2418ce055088c1923c1a')
    
    variant('federation', default=False, description='Support for the ECP Federated runner registration process.')
    patch('federation_b4abe98c0.patch', when='+federation',
          sha256='4505545e9281d10cc9dadf9e7e0a3ce60064a10be73e9715dad43a0165914bff')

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
