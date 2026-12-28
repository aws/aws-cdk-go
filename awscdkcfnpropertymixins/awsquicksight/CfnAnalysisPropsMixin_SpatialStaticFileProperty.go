package awsquicksight


// A static file that contains the geospatial data.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const spatialStaticFileProperty: quicksight.CfnAnalysisPropsMixin.SpatialStaticFileProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-spatialstaticfile.html
//
type CfnAnalysisPropsMixin_SpatialStaticFileProperty struct {
	// The source of the spatial static file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-spatialstaticfile.html#cfn-quicksight-analysis-spatialstaticfile-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// The ID of the spatial static file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-spatialstaticfile.html#cfn-quicksight-analysis-spatialstaticfile-staticfileid
	//
	StaticFileId *string `field:"optional" json:"staticFileId" yaml:"staticFileId"`
}

