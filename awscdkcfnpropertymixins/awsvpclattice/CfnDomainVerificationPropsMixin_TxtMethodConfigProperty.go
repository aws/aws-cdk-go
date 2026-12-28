package awsvpclattice


// Configuration for TXT record-based domain verification method.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const txtMethodConfigProperty: vpclattice.CfnDomainVerificationPropsMixin.TxtMethodConfigProperty = {
//     name: 'name',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-domainverification-txtmethodconfig.html
//
type CfnDomainVerificationPropsMixin_TxtMethodConfigProperty struct {
	// The name of the TXT record that must be created for domain verification.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-domainverification-txtmethodconfig.html#cfn-vpclattice-domainverification-txtmethodconfig-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The value that must be added to the TXT record for domain verification.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-domainverification-txtmethodconfig.html#cfn-vpclattice-domainverification-txtmethodconfig-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

