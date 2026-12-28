package awsrtbfabric


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const listenerConfigProperty: rtbfabric.CfnResponderGatewayPropsMixin.ListenerConfigProperty = {
//     protocols: ['protocols'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-listenerconfig.html
//
type CfnResponderGatewayPropsMixin_ListenerConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-listenerconfig.html#cfn-rtbfabric-respondergateway-listenerconfig-protocols
	//
	Protocols *[]*string `field:"optional" json:"protocols" yaml:"protocols"`
}

