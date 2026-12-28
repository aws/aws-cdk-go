package awsssmcontacts


// Information about when an on-call shift begins and ends.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmcontacts as ssmcontacts } from '@aws-cdk/cfn-property-mixins';
//   const coverageTimeProperty: ssmcontacts.CfnRotationPropsMixin.CoverageTimeProperty = {
//     endTime: 'endTime',
//     startTime: 'startTime',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-coveragetime.html
//
type CfnRotationPropsMixin_CoverageTimeProperty struct {
	// Information about when an on-call rotation shift ends.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-coveragetime.html#cfn-ssmcontacts-rotation-coveragetime-endtime
	//
	EndTime *string `field:"optional" json:"endTime" yaml:"endTime"`
	// Information about when an on-call rotation shift begins.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmcontacts-rotation-coveragetime.html#cfn-ssmcontacts-rotation-coveragetime-starttime
	//
	StartTime *string `field:"optional" json:"startTime" yaml:"startTime"`
}

