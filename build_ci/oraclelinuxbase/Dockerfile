FROM oraclelinux:9
 
ENV GOPATH=/tmp/go
  
RUN dnf install libcurl rsync which gcc g++ bash git rpm curl ruby rpm-build
  
RUN mkdir $HOME/go
RUN curl -fsSL "https://golang.org/dl/go1.23.1.linux-amd64.tar.gz" | tar -C /usr/local -xz
ENV PATH="/usr/local/go/bin:${PATH}"
RUN gem install fpm

