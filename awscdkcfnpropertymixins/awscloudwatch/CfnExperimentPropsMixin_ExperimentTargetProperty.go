package awscloudwatch


// The target that an experiment tests.
//
// Each run specifies the version of the target it tests.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var custom interface{}
//
//   experimentTargetProperty := &ExperimentTargetProperty{
//   	Definition: &TargetDefinitionProperty{
//   		AgentCoreRuntime: &AgentCoreRuntimeDefinitionProperty{
//   			RuntimeArn: jsii.String("runtimeArn"),
//   		},
//   		Custom: custom,
//   		HttpsEndpoint: &HttpsEndpointDefinitionProperty{
//   			BaseUrl: jsii.String("baseUrl"),
//   		},
//   	},
//   	Environment: jsii.String("environment"),
//   	Name: jsii.String("name"),
//   	ServiceName: jsii.String("serviceName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-experimenttarget.html
//
type CfnExperimentPropsMixin_ExperimentTargetProperty struct {
	// The kind of target, with its identity.
	//
	// Set exactly one member.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-experimenttarget.html#cfn-cloudwatch-experiment-experimenttarget-definition
	//
	Definition interface{} `field:"optional" json:"definition" yaml:"definition"`
	// The environment the target runs in, for example beta or prod.
	//
	// Copied, with ServiceName, into every case and run record.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-experimenttarget.html#cfn-cloudwatch-experiment-experimenttarget-environment
	//
	Environment *string `field:"optional" json:"environment" yaml:"environment"`
	// A display name for the target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-experimenttarget.html#cfn-cloudwatch-experiment-experimenttarget-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The service.name of the target's spans. Copied, with Environment, into every case and run record. Control characters, apostrophes and backslashes are not allowed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-experimenttarget.html#cfn-cloudwatch-experiment-experimenttarget-servicename
	//
	ServiceName *string `field:"optional" json:"serviceName" yaml:"serviceName"`
}

