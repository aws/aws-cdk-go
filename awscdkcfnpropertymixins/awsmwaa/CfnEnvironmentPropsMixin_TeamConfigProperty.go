package awsmwaa


// The configuration of a single team in a multi-team environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_mwaa as mwaa } from '@aws-cdk/cfn-property-mixins';
//   const teamConfigProperty: mwaa.CfnEnvironmentPropsMixin.TeamConfigProperty = {
//     dagS3Path: 'dagS3Path',
//     sourceBucketArn: 'sourceBucketArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-teamconfig.html
//
type CfnEnvironmentPropsMixin_TeamConfigProperty struct {
	// Represents an S3 prefix relative to the root of an S3 bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-teamconfig.html#cfn-mwaa-environment-teamconfig-dags3path
	//
	DagS3Path *string `field:"optional" json:"dagS3Path" yaml:"dagS3Path"`
	// ARN for the AWS S3 bucket to use as the source of DAGs and plugins for the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-teamconfig.html#cfn-mwaa-environment-teamconfig-sourcebucketarn
	//
	SourceBucketArn *string `field:"optional" json:"sourceBucketArn" yaml:"sourceBucketArn"`
}

