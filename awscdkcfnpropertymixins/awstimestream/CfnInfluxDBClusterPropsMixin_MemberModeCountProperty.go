package awstimestream


// The number of DB cluster members reporting one instance mode.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   const memberModeCountProperty: timestream.CfnInfluxDBClusterPropsMixin.MemberModeCountProperty = {
//     count: 123,
//     mode: 'mode',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbcluster-membermodecount.html
//
type CfnInfluxDBClusterPropsMixin_MemberModeCountProperty struct {
	// The number of DB cluster members reporting this instance mode.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbcluster-membermodecount.html#cfn-timestream-influxdbcluster-membermodecount-count
	//
	Count *float64 `field:"optional" json:"count" yaml:"count"`
	// The instance mode reported by DB cluster members.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbcluster-membermodecount.html#cfn-timestream-influxdbcluster-membermodecount-mode
	//
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
}

