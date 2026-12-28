package awstranscribe


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transcribe as transcribe } from '@aws-cdk/cfn-property-mixins';
//   const absoluteTimeRangeProperty: transcribe.CfnCallAnalyticsCategoryPropsMixin.AbsoluteTimeRangeProperty = {
//     endTime: 123,
//     first: 123,
//     last: 123,
//     startTime: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-absolutetimerange.html
//
type CfnCallAnalyticsCategoryPropsMixin_AbsoluteTimeRangeProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-absolutetimerange.html#cfn-transcribe-callanalyticscategory-absolutetimerange-endtime
	//
	EndTime *float64 `field:"optional" json:"endTime" yaml:"endTime"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-absolutetimerange.html#cfn-transcribe-callanalyticscategory-absolutetimerange-first
	//
	First *float64 `field:"optional" json:"first" yaml:"first"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-absolutetimerange.html#cfn-transcribe-callanalyticscategory-absolutetimerange-last
	//
	Last *float64 `field:"optional" json:"last" yaml:"last"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-absolutetimerange.html#cfn-transcribe-callanalyticscategory-absolutetimerange-starttime
	//
	StartTime *float64 `field:"optional" json:"startTime" yaml:"startTime"`
}

