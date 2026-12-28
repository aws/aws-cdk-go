package awsquicksight


// The properties for the visualization of null data.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialNullDataSettingsProperty: quicksight.CfnDashboardPropsMixin.GeospatialNullDataSettingsProperty = {
//     symbolStyle: {
//       fillColor: 'fillColor',
//       strokeColor: 'strokeColor',
//       strokeWidth: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialnulldatasettings.html
//
type CfnDashboardPropsMixin_GeospatialNullDataSettingsProperty struct {
	// The symbol style for null data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialnulldatasettings.html#cfn-quicksight-dashboard-geospatialnulldatasettings-symbolstyle
	//
	SymbolStyle interface{} `field:"optional" json:"symbolStyle" yaml:"symbolStyle"`
}

