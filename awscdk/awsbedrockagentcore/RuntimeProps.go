package awsbedrockagentcore

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
)

// Properties for creating a Bedrock Agent Core Runtime resource.
//
// Example:
//   // S3 bucket containing the agent core
//   codeBucket := s3.NewBucket(this, jsii.String("AgentCode"), &BucketProps{
//   	BucketName: jsii.String("my-code-bucket"),
//   	RemovalPolicy: awscdk.RemovalPolicy_DESTROY,
//   })
//
//   // the bucket above needs to contain the agent code
//
//   agentRuntimeArtifact := agentcore.AgentRuntimeArtifact_FromS3(&Location{
//   	BucketName: codeBucket.bucketName,
//   	ObjectKey: jsii.String("deployment_package.zip"),
//   }, agentcore.AgentCoreRuntime_PYTHON_3_12(), []*string{
//   	jsii.String("opentelemetry-instrument"),
//   	jsii.String("main.py"),
//   })
//
//   runtimeInstance := agentcore.NewRuntime(this, jsii.String("MyAgentRuntime"), &RuntimeProps{
//   	RuntimeName: jsii.String("myAgent"),
//   	AgentRuntimeArtifact: agentRuntimeArtifact,
//   })
//
type RuntimeProps struct {
	// The artifact configuration for the agent runtime Contains the container configuration with ECR URI.
	AgentRuntimeArtifact AgentRuntimeArtifact `field:"required" json:"agentRuntimeArtifact" yaml:"agentRuntimeArtifact"`
	// Authorizer configuration for the agent runtime Use RuntimeAuthorizerConfiguration static methods to create the configuration.
	// Default: - RuntimeAuthorizerConfiguration.iam() (IAM authentication)
	//
	AuthorizerConfiguration RuntimeAuthorizerConfiguration `field:"optional" json:"authorizerConfiguration" yaml:"authorizerConfiguration"`
	// Hooks the AgentCore service calls on the agent's container while it builds the runtime.
	// Default: - no build hooks.
	//
	BuildHooks *BuildLifecycleHooks `field:"optional" json:"buildHooks" yaml:"buildHooks"`
	// Optional description for the agent runtime.
	// Default: - No description
	// Length Minimum: 1 , Maximum: 1200.
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Environment variables for the agent runtime - Maximum 50 environment variables - Key: Must be 1-100 characters, start with letter or underscore, contain only letters, numbers, and underscores - Value: Must be 0-2048 characters (per CloudFormation specification).
	// Default: - No environment variables.
	//
	EnvironmentVariables *map[string]*string `field:"optional" json:"environmentVariables" yaml:"environmentVariables"`
	// The IAM role that provides permissions for the agent runtime If not provided, a role will be created automatically.
	// Default: - A new role will be created.
	//
	ExecutionRole awsiam.IRole `field:"optional" json:"executionRole" yaml:"executionRole"`
	// The life cycle configuration for the AgentCore Runtime.
	// Default: - No lifecycle configuration.
	//
	LifecycleConfiguration *LifecycleConfiguration `field:"optional" json:"lifecycleConfiguration" yaml:"lifecycleConfiguration"`
	// Logging configuration for the runtime.
	//
	// Allows sending APPLICATION_LOGS and USAGE_LOGS to CloudWatch Logs, S3, or Kinesis Data Firehose.
	// See: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
	//
	// Default: - No logging configured.
	//
	LoggingConfigs *[]*LoggingConfig `field:"optional" json:"loggingConfigs" yaml:"loggingConfigs"`
	// Whether to create resource policies for log/trace delivery.
	//
	// When `false`, the `AWS::Logs::ResourcePolicy` and `AWS::XRay::ResourcePolicy`
	// are not created. This is useful when deploying many runtimes per account/Region,
	// as each resource policy consumes an account-level quota slot (CloudWatch Logs: 10,
	// X-Ray: lower).
	//
	// Setting `false` means you are responsible for ensuring delivery permissions exist.
	// There are two safe ways to use this:
	// - Same-account delivery to a `/aws/vendedlogs/` log group, where the log-delivery
	//   service-linked role grants write access implicitly.
	// - Attaching the delivery resource policy yourself.
	//
	// Otherwise delivery silently fails: synthesis and deploy succeed, but nothing is delivered.
	// Per the [vended-logs delivery docs](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AWS-logs-infrastructure-V2-CloudWatchLogs.html),
	// a resource policy is required for CloudWatch Logs delivery outside the `/aws/vendedlogs/` same-account case.
	// See: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/cloudwatch_limits_cwl.html
	//
	// Default: true.
	//
	ManageDeliveryResourcePolicy *bool `field:"optional" json:"manageDeliveryResourcePolicy" yaml:"manageDeliveryResourcePolicy"`
	// The minimum memory for each runtime session.
	//
	// Must be a whole number of MiB. The service validates which values are allowed.
	// Default: - the service default.
	//
	MinimumMemory awscdk.Size `field:"optional" json:"minimumMemory" yaml:"minimumMemory"`
	// Network configuration for the agent runtime.
	// Default: - RuntimeNetworkConfiguration.usingPublicNetwork()
	//
	NetworkConfiguration RuntimeNetworkConfiguration `field:"optional" json:"networkConfiguration" yaml:"networkConfiguration"`
	// The platform version of the runtime.
	//
	// When omitted, the property is not rendered and the AgentCore service applies
	// its own default platform version.
	// Default: - the AgentCore service default platform version.
	//
	PlatformVersion PlatformVersion `field:"optional" json:"platformVersion" yaml:"platformVersion"`
	// Protocol configuration for the agent runtime.
	// Default: - ProtocolType.HTTP
	//
	ProtocolConfiguration ProtocolType `field:"optional" json:"protocolConfiguration" yaml:"protocolConfiguration"`
	// Configuration for HTTP request headers that will be passed through to the runtime.
	// Default: - No request headers configured.
	//
	RequestHeaderConfiguration *RequestHeaderConfiguration `field:"optional" json:"requestHeaderConfiguration" yaml:"requestHeaderConfiguration"`
	// The name of the agent runtime Valid characters are a-z, A-Z, 0-9, _ (underscore) Must start with a letter and can be up to 48 characters long Pattern: `^[a-zA-Z][a-zA-Z0-9_]{0,47}$`.
	// Default: - auto generate.
	//
	RuntimeName *string `field:"optional" json:"runtimeName" yaml:"runtimeName"`
	// Tags for the agent runtime A list of key:value pairs of tags to apply to this Runtime resource.
	// Default: {} - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// Whether to enable X-Ray tracing for this runtime. When enabled, traces will be delivered to AWS X-Ray.
	//
	// Tracing requires CloudWatch Transaction Search to be enabled in the account and
	// Region, so that the X-Ray trace segment destination is CloudWatch Logs.
	// Without it the deploy fails. This is a one-time, account-wide setting.
	// See: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability-get-started.html
	//
	// Default: false.
	//
	TracingEnabled *bool `field:"optional" json:"tracingEnabled" yaml:"tracingEnabled"`
}

