package awsquicksight


// The navigation configuration for `CustomActionNavigationOperation` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const localNavigationConfigurationProperty: quicksight.CfnDashboardPropsMixin.LocalNavigationConfigurationProperty = {
//     targetSheetId: 'targetSheetId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-localnavigationconfiguration.html
//
type CfnDashboardPropsMixin_LocalNavigationConfigurationProperty struct {
	// The sheet that is targeted for navigation in the same analysis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-localnavigationconfiguration.html#cfn-quicksight-dashboard-localnavigationconfiguration-targetsheetid
	//
	TargetSheetId *string `field:"optional" json:"targetSheetId" yaml:"targetSheetId"`
}

