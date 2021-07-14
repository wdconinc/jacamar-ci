# Copyright 2013-2020 Lawrence Livermore National Security, LLC and other
# Spack Project Developers. See the top-level COPYRIGHT file for details.
#
# SPDX-License-Identifier: (Apache-2.0 OR MIT)

import os
import platform
import re

from spack import *


class GitlabRunner(MakefilePackage):
    """GitLab Runner is the open source project that is used to run your CI/CD jobs
    and send the results back to GitLab."""

    homepage = 'https://gitlab.com/gitlab-org/gitlab-runner'
    url = 'https://gitlab.com/gitlab-org/gitlab-runner/-/archive/v14.1.0/gitlab-runner-v14.1.0.tar.gz'
    git = 'https://gitlab.com/gitlab-org/gitlab-runner.git'

    maintainers = ['paulbry']
    executables = ['gitlab-runner']

    # Using Git tagged releases as opposed tar going forward avoids issue found in version/revision identification.
    version('main', branch='main')
    version('14.1.0-rc1', sha256='9e11ce97a483dd6203883589a45ad6c30bd06a7993dafaa92eddd6db16ebd1e3')

    depends_on('go@1.15:', type='build')
    depends_on('go-gox', type='build')
    depends_on('git', type='run')
    depends_on('tar', type='run')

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
        if platform.machine() == 'aarch64':
            make('runner-bin-host', 'VERSION={0}'.format(spec.version), 'ARCH=arm64')
        else:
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
