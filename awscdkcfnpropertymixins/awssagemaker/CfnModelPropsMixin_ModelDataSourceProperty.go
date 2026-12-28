package awssagemaker


// Specifies the location of ML model data to deploy.
//
// If specified, you must specify one and only one of the available data sources.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const modelDataSourceProperty: sagemaker.CfnModelPropsMixin.ModelDataSourceProperty = {
//     s3DataSource: {
//       compressionType: 'compressionType',
//       hubAccessConfig: {
//         hubContentArn: 'hubContentArn',
//       },
//       modelAccessConfig: {
//         acceptEula: false,
//       },
//       s3DataType: 's3DataType',
//       s3Uri: 's3Uri',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-model-modeldatasource.html
//
type CfnModelPropsMixin_ModelDataSourceProperty struct {
	// Specifies the S3 location of ML model data to deploy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-model-modeldatasource.html#cfn-sagemaker-model-modeldatasource-s3datasource
	//
	S3DataSource interface{} `field:"optional" json:"s3DataSource" yaml:"s3DataSource"`
}

