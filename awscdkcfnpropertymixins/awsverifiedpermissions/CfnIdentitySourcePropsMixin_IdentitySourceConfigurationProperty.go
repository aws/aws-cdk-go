package awsverifiedpermissions


// A structure that contains configuration information used when creating or updating a new identity source.
//
// > At this time, the only valid member of this structure is a Amazon Cognito user pool configuration.
// >
// > You must specify a `userPoolArn` , and optionally, a `ClientId` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_verifiedpermissions as verifiedpermissions } from '@aws-cdk/cfn-property-mixins';
//   const identitySourceConfigurationProperty: verifiedpermissions.CfnIdentitySourcePropsMixin.IdentitySourceConfigurationProperty = {
//     cognitoUserPoolConfiguration: {
//       clientIds: ['clientIds'],
//       groupConfiguration: {
//         groupEntityType: 'groupEntityType',
//       },
//       userPoolArn: 'userPoolArn',
//     },
//     openIdConnectConfiguration: {
//       entityIdPrefix: 'entityIdPrefix',
//       groupConfiguration: {
//         groupClaim: 'groupClaim',
//         groupEntityType: 'groupEntityType',
//       },
//       issuer: 'issuer',
//       tokenSelection: {
//         accessTokenOnly: {
//           audiences: ['audiences'],
//           principalIdClaim: 'principalIdClaim',
//         },
//         identityTokenOnly: {
//           clientIds: ['clientIds'],
//           principalIdClaim: 'principalIdClaim',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-identitysource-identitysourceconfiguration.html
//
type CfnIdentitySourcePropsMixin_IdentitySourceConfigurationProperty struct {
	// A structure that contains configuration information used when creating or updating an identity source that represents a connection to an Amazon Cognito user pool used as an identity provider for Verified Permissions .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-identitysource-identitysourceconfiguration.html#cfn-verifiedpermissions-identitysource-identitysourceconfiguration-cognitouserpoolconfiguration
	//
	CognitoUserPoolConfiguration interface{} `field:"optional" json:"cognitoUserPoolConfiguration" yaml:"cognitoUserPoolConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-identitysource-identitysourceconfiguration.html#cfn-verifiedpermissions-identitysource-identitysourceconfiguration-openidconnectconfiguration
	//
	OpenIdConnectConfiguration interface{} `field:"optional" json:"openIdConnectConfiguration" yaml:"openIdConnectConfiguration"`
}

