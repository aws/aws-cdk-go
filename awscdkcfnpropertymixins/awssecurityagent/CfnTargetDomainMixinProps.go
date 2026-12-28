package awssecurityagent

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnTargetDomainPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const cfnTargetDomainMixinProps: securityagent.CfnTargetDomainMixinProps = {
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     targetDomainName: 'targetDomainName',
//     verificationMethod: 'verificationMethod',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-targetdomain.html
//
type CfnTargetDomainMixinProps struct {
	// Tags for the target domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-targetdomain.html#cfn-securityagent-targetdomain-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Domain name of the target domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-targetdomain.html#cfn-securityagent-targetdomain-targetdomainname
	//
	TargetDomainName *string `field:"optional" json:"targetDomainName" yaml:"targetDomainName"`
	// Verification method for the target domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-targetdomain.html#cfn-securityagent-targetdomain-verificationmethod
	//
	VerificationMethod *string `field:"optional" json:"verificationMethod" yaml:"verificationMethod"`
}

