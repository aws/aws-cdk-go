package awsquicksight


// The static file.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const staticFileProperty: quicksight.CfnAnalysisPropsMixin.StaticFileProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-staticfile.html
//
type CfnAnalysisPropsMixin_StaticFileProperty struct {
	// The image static file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-staticfile.html#cfn-quicksight-analysis-staticfile-imagestaticfile
	//
	ImageStaticFile interface{} `field:"optional" json:"imageStaticFile" yaml:"imageStaticFile"`
	// The spacial static file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-staticfile.html#cfn-quicksight-analysis-staticfile-spatialstaticfile
	//
	SpatialStaticFile interface{} `field:"optional" json:"spatialStaticFile" yaml:"spatialStaticFile"`
}

