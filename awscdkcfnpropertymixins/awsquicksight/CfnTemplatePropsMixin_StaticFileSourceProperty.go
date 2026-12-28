package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const staticFileSourceProperty: quicksight.CfnTemplatePropsMixin.StaticFileSourceProperty = {
//     s3Options: {
//       bucketName: 'bucketName',
//       objectKey: 'objectKey',
//       region: 'region',
//     },
//     urlOptions: {
//       url: 'url',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-staticfilesource.html
//
type CfnTemplatePropsMixin_StaticFileSourceProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-staticfilesource.html#cfn-quicksight-template-staticfilesource-s3options
	//
	S3Options interface{} `field:"optional" json:"s3Options" yaml:"s3Options"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-staticfilesource.html#cfn-quicksight-template-staticfilesource-urloptions
	//
	UrlOptions interface{} `field:"optional" json:"urlOptions" yaml:"urlOptions"`
}

