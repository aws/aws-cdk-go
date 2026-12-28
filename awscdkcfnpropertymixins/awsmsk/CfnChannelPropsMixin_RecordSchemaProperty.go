package awsmsk


// Record schema configuration for a topic.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const recordSchemaProperty: msk.CfnChannelPropsMixin.RecordSchemaProperty = {
//     gsrArn: 'gsrArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-recordschema.html
//
type CfnChannelPropsMixin_RecordSchemaProperty struct {
	// ARN of Glue Schema Registry resource used for table schema.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-recordschema.html#cfn-msk-channel-recordschema-gsrarn
	//
	GsrArn *string `field:"optional" json:"gsrArn" yaml:"gsrArn"`
}

