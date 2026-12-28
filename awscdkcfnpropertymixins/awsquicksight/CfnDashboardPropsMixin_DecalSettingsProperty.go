package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const decalSettingsProperty: quicksight.CfnDashboardPropsMixin.DecalSettingsProperty = {
//     decalColor: 'decalColor',
//     decalPatternType: 'decalPatternType',
//     decalStyleType: 'decalStyleType',
//     decalVisibility: 'decalVisibility',
//     elementValue: 'elementValue',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-decalsettings.html
//
type CfnDashboardPropsMixin_DecalSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-decalsettings.html#cfn-quicksight-dashboard-decalsettings-decalcolor
	//
	DecalColor *string `field:"optional" json:"decalColor" yaml:"decalColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-decalsettings.html#cfn-quicksight-dashboard-decalsettings-decalpatterntype
	//
	DecalPatternType *string `field:"optional" json:"decalPatternType" yaml:"decalPatternType"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-decalsettings.html#cfn-quicksight-dashboard-decalsettings-decalstyletype
	//
	DecalStyleType *string `field:"optional" json:"decalStyleType" yaml:"decalStyleType"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-decalsettings.html#cfn-quicksight-dashboard-decalsettings-decalvisibility
	//
	DecalVisibility *string `field:"optional" json:"decalVisibility" yaml:"decalVisibility"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-decalsettings.html#cfn-quicksight-dashboard-decalsettings-elementvalue
	//
	ElementValue *string `field:"optional" json:"elementValue" yaml:"elementValue"`
}

