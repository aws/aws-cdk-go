package awsmsk


// Record converter configuration for a topic.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const recordConverterProperty: msk.CfnChannelPropsMixin.RecordConverterProperty = {
//     valueConverter: 'valueConverter',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-recordconverter.html
//
type CfnChannelPropsMixin_RecordConverterProperty struct {
	// Value converter for topic data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-recordconverter.html#cfn-msk-channel-recordconverter-valueconverter
	//
	ValueConverter *string `field:"optional" json:"valueConverter" yaml:"valueConverter"`
}

