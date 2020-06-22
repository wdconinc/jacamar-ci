%{!?_version: %define _version 0.0.0 }

Name:          jacamar
Version:       %{_version}
Release:       1
Summary:       HPC focused CI/CD driver for the GitLab custom executor.

License:       MIT or Apache 2.0
URL:           https://gitlab.com/ecp-ci/jacmar-ci
Vendor:        Exascale Computing Project - 2.4.4
Packager:      Paul Bryant <pbryant@newmexicoconsortium.org>

BuildRequires: bash
BuildRequires: curl
BuildRequires: make
BuildRequires: tar

Conflicts:     %{name}
Conflicts:     %{name}-auth

Provides:      %{name} = %{version}-1
Provides:      %{name}-auth = %{version}-1

%global gbin /usr/bin
%global gitdir %{name}-%{version}

%description
Jacamar CI is an open source projects targeted at providing a
bridge between traidational CI pipelines and HPC resources.
This is accomplished by conforming to the GitLab custom executor
model and providing a robust set of configuration options.

%prep
if [ ! -z %{_disable_source_fetch} ] && [ %{_disable_source_fetch} -ne 1 ]; then
    rm -rf %{gitdir}
    git clone %{url}.git %{gitdir}
    cd %{gitdir}
    %if %{?_gittarget:1}0
        git checkout -f -q %{_gittarget}
    %else
        git checkout -f -q origin/main
    %endif
fi

%build
rm -rf %{name}
cd %{gitdir}
make build BUILDDIR=%{_builddir} VERSION=%{version}

%install
mkdir -p %{buildroot}%{gbin}

install -m 755 %{name} %{buildroot}%{gbin}/%{name}
install -m 755 %{name}-auth %{buildroot}%{gbin}/%{name}-auth

%files
%{gbin}/%{name}
%{gbin}/%{name}-auth
