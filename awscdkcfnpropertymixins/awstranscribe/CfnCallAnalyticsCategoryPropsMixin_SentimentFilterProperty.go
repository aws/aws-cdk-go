package awstranscribe


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transcribe as transcribe } from '@aws-cdk/cfn-property-mixins';
//   const sentimentFilterProperty: transcribe.CfnCallAnalyticsCategoryPropsMixin.SentimentFilterProperty = {
//     absoluteTimeRange: {
//       endTime: 123,
//       first: 123,
//       last: 123,
//       startTime: 123,
//     },
//     negate: false,
//     participantRole: 'participantRole',
//     relativeTimeRange: {
//       endPercentage: 123,
//       first: 123,
//       last: 123,
//       startPercentage: 123,
//     },
//     sentiments: ['sentiments'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-sentimentfilter.html
//
type CfnCallAnalyticsCategoryPropsMixin_SentimentFilterProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-sentimentfilter.html#cfn-transcribe-callanalyticscategory-sentimentfilter-absolutetimerange
	//
	AbsoluteTimeRange interface{} `field:"optional" json:"absoluteTimeRange" yaml:"absoluteTimeRange"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-sentimentfilter.html#cfn-transcribe-callanalyticscategory-sentimentfilter-negate
	//
	Negate interface{} `field:"optional" json:"negate" yaml:"negate"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-sentimentfilter.html#cfn-transcribe-callanalyticscategory-sentimentfilter-participantrole
	//
	ParticipantRole *string `field:"optional" json:"participantRole" yaml:"participantRole"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-sentimentfilter.html#cfn-transcribe-callanalyticscategory-sentimentfilter-relativetimerange
	//
	RelativeTimeRange interface{} `field:"optional" json:"relativeTimeRange" yaml:"relativeTimeRange"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-sentimentfilter.html#cfn-transcribe-callanalyticscategory-sentimentfilter-sentiments
	//
	Sentiments *[]*string `field:"optional" json:"sentiments" yaml:"sentiments"`
}

