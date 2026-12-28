package awsssmcontacts


// Information about the days of the week that the on-call rotation coverage includes.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmcontacts as ssmcontacts } from '@aws-cdk/cfn-property-mixins';
//   const shiftCoverageProperty: ssmcontacts.CfnRotationPropsMixin.ShiftCoverageProperty = {
//     coverageTimes: [{
//       endTime: 'endTime',
//       startTime: 'startTime',
//     }],
//     dayOfWeek: 'dayOfWeek',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-shiftcoverage.html
//
type CfnRotationPropsMixin_ShiftCoverageProperty struct {
	// The start and end times of the shift.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-shiftcoverage.html#cfn-ssmcontacts-rotation-shiftcoverage-coveragetimes
	//
	CoverageTimes interface{} `field:"optional" json:"coverageTimes" yaml:"coverageTimes"`
	// A list of days on which the schedule is active.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-shiftcoverage.html#cfn-ssmcontacts-rotation-shiftcoverage-dayofweek
	//
	DayOfWeek *string `field:"optional" json:"dayOfWeek" yaml:"dayOfWeek"`
}

