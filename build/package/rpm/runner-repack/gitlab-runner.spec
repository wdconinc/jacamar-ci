%{!?_version: %define _version 14.1.0 }
%{!?_branch:  %define _branch  14-1-stable }
%{!?_hash:    %define _hash    8925d9a06fd8e452e2161a768462652a2a13111f  }

# https://github.com/rpm-software-management/rpm/blob/master/macros.in
# build_id links are generated only when the __debug_package global is defined.
%define _build_id_links alldebug
%undefine _missing_build_ids_terminate_build

Name:           gitlab-runner
Version:        %{_version}
Release:        1%{?dist}
Summary:        GitLab Runner v%{version} minimal repackage from source
Packager:       ECP CI Infrastructure <ecp-ci-infrastructure@elist.ornl.gov>

# License details: https://gitlab.com/gitlab-org/gitlab-runner/-/blob/master/LICENSE
License:        MIT
URL:            https://gitlab.com/gitlab-org/gitlab-runner

Requires:       curl
Requires:       git
Requires:       tar

Conflicts:      gitlab-runner-beta
Conflicts:      gitlab-ci-multi-runner
Conflicts:      gitlab-ci-multi-runner-beta
Provides:      gitlab-ci-multi-runner = %{version}-1
Provides:      gitlab-runner = %{version}-1
Prefix:         %{_exec_prefix}

%define  gitDir  %{name}-%{version}

%description

%prep
%if %{undefined _disable_source_fetch}
rm -rf %{gitDir}
git clone %{url}.git --branch %{_branch} --single-branch --depth 1 %{gitDir}
cd %{gitDir}
curHash=$(git log --pretty=format:%H)
bash -c "[[ "%{_hash}" == "${curHash}" ]] && echo "Matching" || exit 1"
%endif

%build
cd %{gitDir}
make runner-bin-host VERSION=%{version}

%install
mkdir -p %{buildroot}%{_bindir}
install -m 755 %{_builddir}/%{gitDir}/out/binaries/gitlab-runner %{buildroot}%{_bindir}/gitlab-runner

%files
%{_bindir}/gitlab-runner
