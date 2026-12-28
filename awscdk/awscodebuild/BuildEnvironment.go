package awscodebuild


// Example:
//   pipeline := pipelines.NewCodePipeline(this, jsii.String("Pipeline"), &CodePipelineProps{
//   	Synth: pipelines.NewShellStep(jsii.String("Synth"), &ShellStepProps{
//   		Input: pipelines.CodePipelineSource_Connection(jsii.String("my-org/my-app"), jsii.String("main"), &ConnectionSourceOptions{
//   			ConnectionArn: jsii.String("arn:aws:codestar-connections:us-east-1:222222222222:connection/7d2469ff-514a-4e4f-9003-5ca4a43cdc41"),
//   		}),
//   		Commands: &[]*string{
//   			jsii.String("npm ci"),
//   			jsii.String("npm run build"),
//   			jsii.String("npx cdk synth"),
//   		},
//   	}),
//
//   	// Turn this on because the pipeline uses Docker image assets
//   	DockerEnabledForSelfMutation: jsii.Boolean(true),
//   })
//
//   pipeline.AddWave(jsii.String("MyWave"), &WaveOptions{
//   	Post: &[]Step{
//   		pipelines.NewCodeBuildStep(jsii.String("RunApproval"), &CodeBuildStepProps{
//   			Commands: &[]*string{
//   				jsii.String("command-from-image"),
//   			},
//   			BuildEnvironment: &BuildEnvironment{
//   				// The user of a Docker image asset in the pipeline requires turning on
//   				// 'dockerEnabledForSelfMutation'.
//   				BuildImage: codebuild.LinuxBuildImage_FromAsset(this, jsii.String("Image"), &DockerImageAssetProps{
//   					Directory: jsii.String("./docker-image"),
//   				}),
//   			},
//   		}),
//   	},
//   })
//
type BuildEnvironment struct {
	// The image used for the builds.
	// Default: LinuxBuildImage.STANDARD_7_0
	//
	BuildImage IBuildImage `field:"optional" json:"buildImage" yaml:"buildImage"`
	// The location of the PEM-encoded certificate for the build project.
	// Default: - No external certificate is added to the project.
	//
	Certificate *BuildEnvironmentCertificate `field:"optional" json:"certificate" yaml:"certificate"`
	// The type of compute to use for this build.
	//
	// See the `ComputeType` enum for the possible values.
	// Default: taken from `#buildImage#defaultComputeType`.
	//
	ComputeType ComputeType `field:"optional" json:"computeType" yaml:"computeType"`
	// The Docker server configuration CodeBuild use to build your Docker image.
	//
	// Security groups configured for Docker servers should allow ingress network traffic
	// from the VPC configured in the project. They should allow ingress on port 9876.
	// Default: - Doesn't use remote docker server.
	//
	DockerServer *DockerServerOptions `field:"optional" json:"dockerServer" yaml:"dockerServer"`
	// The environment variables that your builds can use.
	EnvironmentVariables *map[string]*BuildEnvironmentVariable `field:"optional" json:"environmentVariables" yaml:"environmentVariables"`
	// Fleet resource for a reserved capacity CodeBuild project.
	//
	// Fleets allow for process builds or tests to run immediately and reduces build durations,
	// by reserving compute resources for your projects.
	//
	// You will be charged for the resources in the fleet, even if they are idle.
	// See: https://docs.aws.amazon.com/codebuild/latest/userguide/fleets.html
	//
	// Default: - No fleet will be attached to the project, which will remain on-demand.
	//
	Fleet IFleet `field:"optional" json:"fleet" yaml:"fleet"`
	// The host operating system kernel used for the builds.
	//
	// The host kernel does not affect the build environment operating system,
	// which is determined by the `buildImage`.
	//
	// Only supported by the `LINUX_CONTAINER`, `ARM_CONTAINER`, `LINUX_EC2` and `ARM_EC2`
	// environment types. Not supported by Windows, Lambda or Mac build images.
	// See: https://docs.aws.amazon.com/codebuild/latest/APIReference/API_ProjectEnvironment.html#CodeBuild-Type-ProjectEnvironment-hostKernel
	//
	// Default: - the default host kernel chosen by CodeBuild for the build image.
	//
	HostKernel HostKernel `field:"optional" json:"hostKernel" yaml:"hostKernel"`
	// Indicates how the project builds Docker images.
	//
	// Specify true to enable
	// running the Docker daemon inside a Docker container. This value must be
	// set to true only if this build project will be used to build Docker
	// images, and the specified build environment image is not one provided by
	// AWS CodeBuild with Docker support. Otherwise, all associated builds that
	// attempt to interact with the Docker daemon will fail.
	// Default: false.
	//
	Privileged *bool `field:"optional" json:"privileged" yaml:"privileged"`
}

