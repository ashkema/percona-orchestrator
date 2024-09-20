FROM artifactory.wgdp.io/orchestrator/orchestrator-build/oraclelinuxbase:0.1

ARG ARTIFACTORY_TOKEN
ARG ARTIFACTORY_USERNAME
ARG REPOSITORY
ARG TAG

# Build orchestrator binary and packages
RUN mkdir -p $GOPATH/src/github.com/github/orchestrator
WORKDIR $GOPATH/src/github.com/github/orchestrator
COPY . .
RUN bash build.sh -P
RUN mkdir -p /orchestrator_build/build/bin/orchestrator
RUN cp -r build/bin/orchestrator /orchestrator_build/build/bin/orchestrator
RUN cp -r $(find /tmp/orchestrator-release -type d -name orchestrator -maxdepth 2)/ /orchestrator_build
RUN cp -r $(find /tmp/orchestrator-release -type d -name orchestrator-cli -maxdepth 2)/ /orchestrator_build
RUN cp -r $(find /tmp/orchestrator-release -type d -name orchestrator-client -maxdepth 2)/ /orchestrator_build
RUN cp -r $(find /tmp/orchestrator-release -type f -name "orchestrator-*" -maxdepth 1) /orchestrator_build
RUN cp conf/orchestrator-sample-sqlite.conf.json /etc/orchestrator.conf.json
RUN cp conf/orchestrator-sample-sqlite.conf.json /orchestrator_build

# Turn into tar so it can be uploaded to artifactory
RUN tar cf /orchestrator_build:${TAG}.tar /orchestrator_build

# Push binaries to artifactory
RUN curl -u${ARTIFACTORY_USERNAME}:${ARTIFACTORY_TOKEN} -T /orchestrator_build:${TAG}.tar https://${REPOSITORY}
