package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const amazonConnectGuideAssociationDataProperty: wisdom.CfnContentAssociationPropsMixin.AmazonConnectGuideAssociationDataProperty = {
//     flowId: 'flowId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-contentassociation-amazonconnectguideassociationdata.html
//
type CfnContentAssociationPropsMixin_AmazonConnectGuideAssociationDataProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-contentassociation-amazonconnectguideassociationdata.html#cfn-wisdom-contentassociation-amazonconnectguideassociationdata-flowid
	//
	FlowId *string `field:"optional" json:"flowId" yaml:"flowId"`
}

