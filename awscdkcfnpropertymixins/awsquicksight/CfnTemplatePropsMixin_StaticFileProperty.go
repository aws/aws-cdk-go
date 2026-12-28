package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const staticFileProperty: quicksight.CfnTemplatePropsMixin.StaticFileProperty = {
//     imageStaticFile: {
//       source: {
//         s3Options: {
//           bucketName: 'bucketName',
//           objectKey: 'objectKey',
//           region: 'region',
//         },
//         urlOptions: {
//           url: 'url',
//         },
//       },
//       staticFileId: 'staticFileId',
//     },
//     spatialStaticFile: {
//       source: {
//         s3Options: {
//           bucketName: 'bucketName',
//           objectKey: 'objectKey',
//           region: 'region',
//         },
//         urlOptions: {
//           url: 'url',
//         },
//       },
//       staticFileId: 'staticFileId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-staticfile.html
//
type CfnTemplatePropsMixin_StaticFileProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-staticfile.html#cfn-quicksight-template-staticfile-imagestaticfile
	//
	ImageStaticFile interface{} `field:"optional" json:"imageStaticFile" yaml:"imageStaticFile"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-staticfile.html#cfn-quicksight-template-staticfile-spatialstaticfile
	//
	SpatialStaticFile interface{} `field:"optional" json:"spatialStaticFile" yaml:"spatialStaticFile"`
}

