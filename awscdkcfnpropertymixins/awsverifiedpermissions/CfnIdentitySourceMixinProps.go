package awsverifiedpermissions


// Properties for CfnIdentitySourcePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_verifiedpermissions as verifiedpermissions } from '@aws-cdk/cfn-property-mixins';
//   const cfnIdentitySourceMixinProps: verifiedpermissions.CfnIdentitySourceMixinProps = {
//     configuration: {
//       cognitoUserPoolConfiguration: {
//         clientIds: ['clientIds'],
//         groupConfiguration: {
//           groupEntityType: 'groupEntityType',
//         },
//         userPoolArn: 'userPoolArn',
//       },
//       openIdConnectConfiguration: {
//         entityIdPrefix: 'entityIdPrefix',
//         groupConfiguration: {
//           groupClaim: 'groupClaim',
//           groupEntityType: 'groupEntityType',
//         },
//         issuer: 'issuer',
//         tokenSelection: {
//           accessTokenOnly: {
//             audiences: ['audiences'],
//             principalIdClaim: 'principalIdClaim',
//           },
//           identityTokenOnly: {
//             clientIds: ['clientIds'],
//             principalIdClaim: 'principalIdClaim',
//           },
//         },
//       },
//     },
//     policyStoreId: 'policyStoreId',
//     principalEntityType: 'principalEntityType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-verifiedpermissions-identitysource.html
//
type CfnIdentitySourceMixinProps struct {
	// Contains configuration information used when creating a new identity source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-verifiedpermissions-identitysource.html#cfn-verifiedpermissions-identitysource-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
	// Specifies the ID of the policy store in which you want to store this identity source.
	//
	// Only policies and requests made using this policy store can reference identities from the identity provider configured in the new identity source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-verifiedpermissions-identitysource.html#cfn-verifiedpermissions-identitysource-policystoreid
	//
	PolicyStoreId *string `field:"optional" json:"policyStoreId" yaml:"policyStoreId"`
	// Specifies the namespace and data type of the principals generated for identities authenticated by the new identity source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-verifiedpermissions-identitysource.html#cfn-verifiedpermissions-identitysource-principalentitytype
	//
	PrincipalEntityType *string `field:"optional" json:"principalEntityType" yaml:"principalEntityType"`
}

