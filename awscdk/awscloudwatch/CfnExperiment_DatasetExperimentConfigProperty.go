package awscloudwatch


// Configuration for a DATASET experiment, whose runs test the target against a dataset's cases.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   datasetExperimentConfigProperty := &DatasetExperimentConfigProperty{
//   	ExecutionRoleArn: jsii.String("executionRoleArn"),
//   	ResultsLogGroup: jsii.String("resultsLogGroup"),
//
//   	// the properties below are optional
//   	CollectTraceStats: jsii.Boolean(false),
//   	TraceLogGroups: &[]*string{
//   		jsii.String("traceLogGroups"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-datasetexperimentconfig.html
//
type CfnExperiment_DatasetExperimentConfigProperty struct {
	// The ARN of the IAM role that the service assumes to perform hosted runs and write run records.
	//
	// The role's trust policy must allow the CloudWatch service principal to assume it, with conditions on the experiment's account (aws:SourceAccount) and ARN (aws:SourceArn).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-datasetexperimentconfig.html#cfn-cloudwatch-experiment-datasetexperimentconfig-executionrolearn
	//
	ExecutionRoleArn *string `field:"required" json:"executionRoleArn" yaml:"executionRoleArn"`
	// The name of a Standard-class log group in the account for run results, starting with /aws/cloudwatch/experiments/.
	//
	// Each run writes to its own log stream in it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-datasetexperimentconfig.html#cfn-cloudwatch-experiment-datasetexperimentconfig-resultsloggroup
	//
	ResultsLogGroup *string `field:"required" json:"resultsLogGroup" yaml:"resultsLogGroup"`
	// Whether to collect statistics from the target's spans after each run ends.
	//
	// When true, the execution role needs telemetry query permissions, and the queries are billed to the account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-datasetexperimentconfig.html#cfn-cloudwatch-experiment-datasetexperimentconfig-collecttracestats
	//
	CollectTraceStats interface{} `field:"optional" json:"collectTraceStats" yaml:"collectTraceStats"`
	// The log groups that contain the target's spans, if they are not in aws/spans.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-datasetexperimentconfig.html#cfn-cloudwatch-experiment-datasetexperimentconfig-traceloggroups
	//
	TraceLogGroups *[]*string `field:"optional" json:"traceLogGroups" yaml:"traceLogGroups"`
}

