package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const spatialStaticFileProperty: quicksight.CfnTemplatePropsMixin.SpatialStaticFileProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-spatialstaticfile.html
//
type CfnTemplatePropsMixin_SpatialStaticFileProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-spatialstaticfile.html#cfn-quicksight-template-spatialstaticfile-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-spatialstaticfile.html#cfn-quicksight-template-spatialstaticfile-staticfileid
	//
	StaticFileId *string `field:"optional" json:"staticFileId" yaml:"staticFileId"`
}

