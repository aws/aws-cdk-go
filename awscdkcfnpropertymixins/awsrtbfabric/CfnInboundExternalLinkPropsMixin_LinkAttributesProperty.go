package awsrtbfabric


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const linkAttributesProperty: rtbfabric.CfnInboundExternalLinkPropsMixin.LinkAttributesProperty = {
//     customerProvidedId: 'customerProvidedId',
//     responderErrorMasking: [{
//       action: 'action',
//       httpCode: 'httpCode',
//       loggingTypes: ['loggingTypes'],
//       responseLoggingPercentage: 123,
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-inboundexternallink-linkattributes.html
//
type CfnInboundExternalLinkPropsMixin_LinkAttributesProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-inboundexternallink-linkattributes.html#cfn-rtbfabric-inboundexternallink-linkattributes-customerprovidedid
	//
	CustomerProvidedId *string `field:"optional" json:"customerProvidedId" yaml:"customerProvidedId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-inboundexternallink-linkattributes.html#cfn-rtbfabric-inboundexternallink-linkattributes-respondererrormasking
	//
	ResponderErrorMasking interface{} `field:"optional" json:"responderErrorMasking" yaml:"responderErrorMasking"`
}

