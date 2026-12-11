package awslambda

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnMicrovmImagePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnMicrovmImageMixinProps := &CfnMicrovmImageMixinProps{
//   	AdditionalOsCapabilities: &[]*string{
//   		jsii.String("additionalOsCapabilities"),
//   	},
//   	BaseImageArn: jsii.String("baseImageArn"),
//   	BaseImageVersion: jsii.String("baseImageVersion"),
//   	BuildRoleArn: jsii.String("buildRoleArn"),
//   	CodeArtifact: &CodeArtifactProperty{
//   		Uri: jsii.String("uri"),
//   	},
//   	CpuConfigurations: &[]interface{}{
//   		&CpuConfigurationProperty{
//   			Architecture: jsii.String("architecture"),
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	EgressNetworkConnectors: &[]*string{
//   		jsii.String("egressNetworkConnectors"),
//   	},
//   	EnvironmentVariables: &[]interface{}{
//   		&EnvironmentVariableProperty{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Hooks: &HooksProperty{
//   		MicrovmHooks: &MicrovmHooksProperty{
//   			Resume: jsii.String("resume"),
//   			ResumeTimeoutInSeconds: jsii.Number(123),
//   			Run: jsii.String("run"),
//   			RunTimeoutInSeconds: jsii.Number(123),
//   			Suspend: jsii.String("suspend"),
//   			SuspendTimeoutInSeconds: jsii.Number(123),
//   			Terminate: jsii.String("terminate"),
//   			TerminateTimeoutInSeconds: jsii.Number(123),
//   		},
//   		MicrovmImageHooks: &MicrovmImageHooksProperty{
//   			Ready: jsii.String("ready"),
//   			ReadyTimeoutInSeconds: jsii.Number(123),
//   			Validate: jsii.String("validate"),
//   			ValidateTimeoutInSeconds: jsii.Number(123),
//   		},
//   		Port: jsii.Number(123),
//   	},
//   	KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   	Logging: &LoggingProperty{
//   		CloudWatch: &CloudWatchLoggingProperty{
//   			LogGroup: jsii.String("logGroup"),
//   			LogStream: jsii.String("logStream"),
//   		},
//   		Disabled: jsii.Boolean(false),
//   	},
//   	Name: jsii.String("name"),
//   	Resources: &[]interface{}{
//   		&ResourcesProperty{
//   			MinimumMemoryInMiB: jsii.Number(123),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html
//
type CfnMicrovmImageMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-additionaloscapabilities
	//
	AdditionalOsCapabilities *[]*string `field:"optional" json:"additionalOsCapabilities" yaml:"additionalOsCapabilities"`
	// ARN of the base MicroVM image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-baseimagearn
	//
	BaseImageArn *string `field:"optional" json:"baseImageArn" yaml:"baseImageArn"`
	// Specific version of the base MicroVM image to use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-baseimageversion
	//
	BaseImageVersion *string `field:"optional" json:"baseImageVersion" yaml:"baseImageVersion"`
	// ARN of the IAM build role.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-buildrolearn
	//
	BuildRoleArn *string `field:"optional" json:"buildRoleArn" yaml:"buildRoleArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-codeartifact
	//
	CodeArtifact interface{} `field:"optional" json:"codeArtifact" yaml:"codeArtifact"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-cpuconfigurations
	//
	CpuConfigurations interface{} `field:"optional" json:"cpuConfigurations" yaml:"cpuConfigurations"`
	// Human-readable description of the MicroVM image and its purpose.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-egressnetworkconnectors
	//
	EgressNetworkConnectors *[]*string `field:"optional" json:"egressNetworkConnectors" yaml:"egressNetworkConnectors"`
	// Environment variables to set in the container during the snapshot build.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-environmentvariables
	//
	EnvironmentVariables interface{} `field:"optional" json:"environmentVariables" yaml:"environmentVariables"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-hooks
	//
	Hooks interface{} `field:"optional" json:"hooks" yaml:"hooks"`
	// The customer managed KMS key used to encrypt the MicroVM image configuration at rest.
	//
	// When omitted, a service owned key is used.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-kmskeyidentifier
	//
	KmsKeyIdentifier *string `field:"optional" json:"kmsKeyIdentifier" yaml:"kmsKeyIdentifier"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-logging
	//
	Logging interface{} `field:"optional" json:"logging" yaml:"logging"`
	// Unique name for the MicroVM image within the account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-resources
	//
	Resources interface{} `field:"optional" json:"resources" yaml:"resources"`
	// Key-value pairs to associate with the MicroVM image for organization and management.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-microvmimage.html#cfn-lambda-microvmimage-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

