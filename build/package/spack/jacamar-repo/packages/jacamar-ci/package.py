# Copyright 2013-2020 Lawrence Livermore National Security, LLC and other
# Spack Project Developers. See the top-level COPYRIGHT file for details.
#
# SPDX-License-Identifier: (Apache-2.0 OR MIT)

import os
import re
from spack import *


class JacamarCi(MakefilePackage):
    """HPC focused CI/CD driver for the GitLab custom executor."""

    homepage = "https://gitlab.com/ecp-ci/jacamar-ci"
    url      = "https://gitlab.com/ecp-ci/jacamar-ci/-/archive/v0.1.0/jacamar-ci-v0.1.0.tar.gz"
    git      = "https://gitlab.com/ecp-ci/jacamar-ci.git"

    maintainers = ['paulbry']
    executables = ['jacamar', 'jacamar-auth']

    version('develop', branch='develop')
    version('0.3.0', sha256='ce4e619eb88d99bcc795e782a3ad584e2b6038100e3d30be5e12f62bead56a2e')

    depends_on('go@1.15:', type=('build'))
    depends_on('gitlab-runner+jacamar', type=('run'))
    
    conflicts('platform=darwin', msg='Jacamar CI does not support MacOS')
    
    @classmethod
    def determine_spec_details(cls, prefix, exes_in_prefix):
        exe_to_path = dict(
            (os.path.basename(p), p) for p in exes_in_prefix
        )
        if 'jacamar' not in exe_to_path:
            return None

        jacamar = spack.util.executable.Executable(exe_to_path['jacamar'])
        output = jacamar('--version', output=str)
        if output:
            match = re.search(r'Version:\s*(\S+)', output)
            if match:
                version_str = match.group(1)
                return Spec('jacamar@{0}'.format(version_str))

    def build(self, spec, prefix):
        env['GOPATH'] = '{0}/go-path'.format(self.stage.source_path)
        mkdir(env['GOPATH'])
        if spec.version == Version('develop'):
            make('build') 
        else:
            make('build', 'VERSION={0}'.format(spec.version))
    
    def install(self, spec, prefix):
        make('install', 'PREFIX={0}'.format(prefix))
