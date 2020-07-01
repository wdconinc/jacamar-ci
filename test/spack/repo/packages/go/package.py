from spack import *


class Go(Package):
    """The golang compiler and build environment (binary deployment for ppc64le)"""
    homepage = "https://golang.org"
    url = 'https://dl.google.com/go/go1.14.4.linux-ppc64le.tar.gz'

    extendable = True

    version('1.14.4', sha256='b335f85bc935ca3f553ad1bac37da311aaec887ffd8a48cb58a0abb0d8adf324')

    provides('golang')

    depends_on('git', type=('build', 'link', 'run'))

    def install(self, spec, prefix):
        tar = which("tar")
        tar('-C', prefix, '-xzf', self.stage.archive_file, '--strip', '1')
