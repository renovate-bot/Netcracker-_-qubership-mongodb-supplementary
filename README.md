<!-- #GFCFilterMarkerStart# -->

[[_TOC_]]

<!-- #GFCFilterMarkerEnd# --> 

# MongoDB Services

## Repository Structure

* `./api` - directory with API for MongoDB Services, it contains all parameters definition required for MongoDB Services to start reconciliation process.
* `./bin` - directory with `controller-gen` binary that is called from Makefile to generate CRD and deep copy methods.
* `./build` - the directory with entrypoint for Docker image of MongoDB Services.
* `./charts` - the directory with HELM chart for MongoDB Services.
* `./hack` - the directory with licence file.
* `./config` - the directory contains k8s templates, not used in our project.
* `./controller` - the directory with licence file.
* `./pkg` - the directory with source code.
* `.gitlab-ci.yml` - the CI/CD pipelines configuration.
* `./build.sh` - the entrypoint for build job, it starts docker image build and copies charts.
* `./description.yaml` - descibes buld sructure of MongoDB Services docker image.
* `./Dockerfile` - the Dockerfile for MongoDB Services docker image.
* `./go.mod` - the go.mod of the project.
* `./go.sum` - the go.sum of the project.
* `./main.go` - the entrypoint of the MongoDB Services.
* `./Makefile` - the Makefile to generate CRD and other code.
* `./module_test.go` - the unit tests of MongoDB Services.
* `./PROJECT` - the file is used to track the info used to scaffold the project.
* `./renovate.json` - the configuration for renovate bot.

### Smoke Tests

There are no smoke tests.

### How to Debug

The information on debug is provided below.

####  Services

To debug Operator in VSCode you can use `Launch MongoDB Services` configuration which is already defined in 
`.vscode/launch.json` file. 

The developer should configure environment variables: 

* `KUBECONFIG` - developer **need to define** `KUBECONFIG` environment variable
  which should contains path to the kube-config file. It can be defined on configuration level
  or on the level of user's environment variables.
* `NAMESPACE` - namespace, in which custom resources should be proceeded.


## Useful Links

* [Installation guide](/docs/public/installation_guide.md).
* [Troubleshooting guide](/docs/public/troubleshooting.md).
* [Architecture Guide](/docs/public/architecture.md).
