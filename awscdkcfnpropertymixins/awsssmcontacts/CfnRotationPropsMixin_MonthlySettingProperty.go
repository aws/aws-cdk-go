package awsssmcontacts


// Information about on-call rotations that recur monthly.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmcontacts as ssmcontacts } from '@aws-cdk/cfn-property-mixins';
//   const monthlySettingProperty: ssmcontacts.CfnRotationPropsMixin.MonthlySettingProperty = {
//     dayOfMonth: 123,
//     handOffTime: 'handOffTime',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-monthlysetting.html
//
type CfnRotationPropsMixin_MonthlySettingProperty struct {
	// The day of the month when monthly recurring on-call rotations begin.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-monthlysetting.html#cfn-ssmcontacts-rotation-monthlysetting-dayofmonth
	//
	DayOfMonth *float64 `field:"optional" json:"dayOfMonth" yaml:"dayOfMonth"`
	// The time of day when a monthly recurring on-call shift rotation begins.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-monthlysetting.html#cfn-ssmcontacts-rotation-monthlysetting-handofftime
	//
	HandOffTime *string `field:"optional" json:"handOffTime" yaml:"handOffTime"`
}

