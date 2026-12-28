package awssso


// The configuration of a trusted token issuer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sso as sso } from '@aws-cdk/cfn-property-mixins';
//   const trustedTokenIssuerConfigurationProperty: sso.CfnTrustedTokenIssuerPropsMixin.TrustedTokenIssuerConfigurationProperty = {
//     oidcJwtConfiguration: {
//       claimAttributePath: 'claimAttributePath',
//       identityStoreAttributePath: 'identityStoreAttributePath',
//       issuerUrl: 'issuerUrl',
//       jwksRetrievalOption: 'jwksRetrievalOption',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-trustedtokenissuer-trustedtokenissuerconfiguration.html
//
type CfnTrustedTokenIssuerPropsMixin_TrustedTokenIssuerConfigurationProperty struct {
	// The configuration settings for a trusted token issuer that uses OIDC with JWTs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-trustedtokenissuer-trustedtokenissuerconfiguration.html#cfn-sso-trustedtokenissuer-trustedtokenissuerconfiguration-oidcjwtconfiguration
	//
	OidcJwtConfiguration interface{} `field:"optional" json:"oidcJwtConfiguration" yaml:"oidcJwtConfiguration"`
}

