package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnExperimentPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var custom interface{}
//
//   cfnExperimentMixinProps := &CfnExperimentMixinProps{
//   	Description: jsii.String("description"),
//   	ExperimentConfig: &ExperimentConfigProperty{
//   		Dataset: &DatasetExperimentConfigProperty{
//   			CollectTraceStats: jsii.Boolean(false),
//   			ExecutionRoleArn: jsii.String("executionRoleArn"),
//   			ResultsLogGroup: jsii.String("resultsLogGroup"),
//   			TraceLogGroups: &[]*string{
//   				jsii.String("traceLogGroups"),
//   			},
//   		},
//   	},
//   	ExperimentType: jsii.String("experimentType"),
//   	Name: jsii.String("name"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Target: &ExperimentTargetProperty{
//   		Definition: &TargetDefinitionProperty{
//   			AgentCoreRuntime: &AgentCoreRuntimeDefinitionProperty{
//   				RuntimeArn: jsii.String("runtimeArn"),
//   			},
//   			Custom: custom,
//   			HttpsEndpoint: &HttpsEndpointDefinitionProperty{
//   				BaseUrl: jsii.String("baseUrl"),
//   			},
//   		},
//   		Environment: jsii.String("environment"),
//   		Name: jsii.String("name"),
//   		ServiceName: jsii.String("serviceName"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-experiment.html
//
type CfnExperimentMixinProps struct {
	// A description of the experiment.
	//
	// Up to 1,024 characters, with no control characters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-experiment.html#cfn-cloudwatch-experiment-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The configuration for an experiment's type.
	//
	// Set exactly one member, matching ExperimentType.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-experiment.html#cfn-cloudwatch-experiment-experimentconfig
	//
	ExperimentConfig interface{} `field:"optional" json:"experimentConfig" yaml:"experimentConfig"`
	// The type of the experiment, which determines what its runs test the target against.
	//
	// Cannot be changed after the experiment is created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-experiment.html#cfn-cloudwatch-experiment-experimenttype
	//
	ExperimentType *string `field:"optional" json:"experimentType" yaml:"experimentType"`
	// The name of the experiment, 1 to 256 characters with no control characters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-experiment.html#cfn-cloudwatch-experiment-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-experiment.html#cfn-cloudwatch-experiment-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The target that an experiment tests.
	//
	// Each run specifies the version of the target it tests.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-experiment.html#cfn-cloudwatch-experiment-target
	//
	Target interface{} `field:"optional" json:"target" yaml:"target"`
}

