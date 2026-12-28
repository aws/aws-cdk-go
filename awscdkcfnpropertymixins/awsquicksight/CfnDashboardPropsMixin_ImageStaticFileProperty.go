package awsquicksight


// A static file that contains an image.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const imageStaticFileProperty: quicksight.CfnDashboardPropsMixin.ImageStaticFileProperty = {
//     source: {
//       s3Options: {
//         bucketName: 'bucketName',
//         objectKey: 'objectKey',
//         region: 'region',
//       },
//       urlOptions: {
//         url: 'url',
//       },
//     },
//     staticFileId: 'staticFileId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagestaticfile.html
//
type CfnDashboardPropsMixin_ImageStaticFileProperty struct {
	// The source of the image static file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagestaticfile.html#cfn-quicksight-dashboard-imagestaticfile-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// The ID of the static file that contains an image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagestaticfile.html#cfn-quicksight-dashboard-imagestaticfile-staticfileid
	//
	StaticFileId *string `field:"optional" json:"staticFileId" yaml:"staticFileId"`
}

