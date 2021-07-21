%{!?_version: %define _version 0.7.0 }
%{!?_opt_prefix: %define _opt_prefix /opt }

# https://github.com/rpm-software-management/rpm/blob/master/macros.in
# build_id links are generated only when the __debug_package global is defined.
%define _build_id_links alldebug
%undefine _missing_build_ids_terminate_build

%global jac %{_opt_prefix}/jacamar
%global usr gitlab-runner

Name:           jacamar-ci
Version:        %{_version}
Release:        1%{?dist}
Summary:        HPC focused CI/CD driver for the GitLab custom executor model for use with ${usr} accoutn and capabilities.
Vendor:         Exascale Computing Project - 2.4.4.04
Packager:       ECP CI Infrastructure <ecp-ci-infrastructure@elist.ornl.gov>

# License details: https://gitlab.com/ecp-ci/jacamar-ci/-/blob/develop/LICENSE
License:        Apache 2.0 or MIT
URL:            https://gitlab.com/ecp-ci/%{name}
Source0:        https://gitlab.com/ecp-ci/%{name}/-/archive/v%{version}/%{name}-v%{version}.tar.gz

# Go is required for build but a newer version (see go.mod)
# than is available on most distributions.
BuildRequires:  git
BuildRequires:  glibc
BuildRequires:  libseccomp
BuildRequires:  make

Requires:  bash
Requires:  git
Requires:  gitlab-runner

Prefix: %{_exec_prefix}
Prefix: %{_opt_prefix}

%description
Jacamar CI is the HPC focused CI/CD driver for GitLab’s custom executor. The core goal
is to offer a maintainable, yet extensively configurable tool that will allow for the
use of GitLab’s robust testing model on unique HPC test resources. Allowing teams to
integrate potentially existing pipelines on powerful scientific development environments.

%prep
%if %{defined _sha256sum}
echo "%{_sha256sum}  %SOURCE0" | sha256sum -c -
%endif
%setup -q -n %{name}-v%{version}

%build

make build VERSION=%{version}

%pre

if ! id -u "%{usr}" >/dev/null 2>/dev/null; then
  echo "GitLab user (%{usr}) not found on system, must be present for installation."
  exit 1
fi

%install

mkdir -p %{buildroot}%{jac}/bin
mkdir -p %{buildroot}%{_bindir}

install -m 700 binaries/jacamar-auth %{buildroot}%{jac}/bin
install -m 755 binaries/jacamar %{buildroot}%{_bindir}

%files

%attr(0700, gitlab-runner, gitlab-runner) %{jac}
%caps(cap_setuid,cap_setgid+ep) %{jac}/bin/jacamar-auth
%{_bindir}/jacamar
