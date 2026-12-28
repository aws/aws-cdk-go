package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialDataSourceItemProperty: quicksight.CfnTemplatePropsMixin.GeospatialDataSourceItemProperty = {
//     staticFileDataSource: {
//       staticFileId: 'staticFileId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialdatasourceitem.html
//
type CfnTemplatePropsMixin_GeospatialDataSourceItemProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialdatasourceitem.html#cfn-quicksight-template-geospatialdatasourceitem-staticfiledatasource
	//
	StaticFileDataSource interface{} `field:"optional" json:"staticFileDataSource" yaml:"staticFileDataSource"`
}

