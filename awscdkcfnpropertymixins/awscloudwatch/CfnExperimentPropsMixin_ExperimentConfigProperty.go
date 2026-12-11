package awscloudwatch


// The configuration for an experiment's type.
//
// Set exactly one member, matching ExperimentType.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   experimentConfigProperty := &ExperimentConfigProperty{
//   	Dataset: &DatasetExperimentConfigProperty{
//   		CollectTraceStats: jsii.Boolean(false),
//   		ExecutionRoleArn: jsii.String("executionRoleArn"),
//   		ResultsLogGroup: jsii.String("resultsLogGroup"),
//   		TraceLogGroups: &[]*string{
//   			jsii.String("traceLogGroups"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-experimentconfig.html
//
type CfnExperimentPropsMixin_ExperimentConfigProperty struct {
	// Configuration for a DATASET experiment, whose runs test the target against a dataset's cases.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-experimentconfig.html#cfn-cloudwatch-experiment-experimentconfig-dataset
	//
	Dataset interface{} `field:"optional" json:"dataset" yaml:"dataset"`
}

