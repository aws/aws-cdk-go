package awssagemaker


// The Amazon S3 data source for an AI workload.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const aIWorkloadS3DataSourceProperty: sagemaker.CfnAIWorkloadConfigPropsMixin.AIWorkloadS3DataSourceProperty = {
//     s3Uri: 's3Uri',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aiworkloads3datasource.html
//
type CfnAIWorkloadConfigPropsMixin_AIWorkloadS3DataSourceProperty struct {
	// The Amazon S3 URI of the data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aiworkloads3datasource.html#cfn-sagemaker-aiworkloadconfig-aiworkloads3datasource-s3uri
	//
	S3Uri *string `field:"optional" json:"s3Uri" yaml:"s3Uri"`
}

