package awsquicksight


// The configuration for applying a filter to specific sheets or visuals.
//
// You can apply this filter to multiple visuals that are on one sheet or to all visuals on a sheet.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const selectedSheetsFilterScopeConfigurationProperty: quicksight.CfnDashboardPropsMixin.SelectedSheetsFilterScopeConfigurationProperty = {
//     sheetVisualScopingConfigurations: [{
//       scope: 'scope',
//       sheetId: 'sheetId',
//       visualIds: ['visualIds'],
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-selectedsheetsfilterscopeconfiguration.html
//
type CfnDashboardPropsMixin_SelectedSheetsFilterScopeConfigurationProperty struct {
	// The sheet ID and visual IDs of the sheet and visuals that the filter is applied to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-selectedsheetsfilterscopeconfiguration.html#cfn-quicksight-dashboard-selectedsheetsfilterscopeconfiguration-sheetvisualscopingconfigurations
	//
	SheetVisualScopingConfigurations interface{} `field:"optional" json:"sheetVisualScopingConfigurations" yaml:"sheetVisualScopingConfigurations"`
}

