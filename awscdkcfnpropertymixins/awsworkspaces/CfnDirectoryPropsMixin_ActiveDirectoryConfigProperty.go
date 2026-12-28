package awsworkspaces


// Information about the Active Directory config.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspaces as workspaces } from '@aws-cdk/cfn-property-mixins';
//   const activeDirectoryConfigProperty: workspaces.CfnDirectoryPropsMixin.ActiveDirectoryConfigProperty = {
//     domainName: 'domainName',
//     serviceAccountSecretArn: 'serviceAccountSecretArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-activedirectoryconfig.html
//
type CfnDirectoryPropsMixin_ActiveDirectoryConfigProperty struct {
	// The name of the domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-activedirectoryconfig.html#cfn-workspaces-directory-activedirectoryconfig-domainname
	//
	DomainName *string `field:"optional" json:"domainName" yaml:"domainName"`
	// Indicates the secret ARN on the service account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-activedirectoryconfig.html#cfn-workspaces-directory-activedirectoryconfig-serviceaccountsecretarn
	//
	ServiceAccountSecretArn *string `field:"optional" json:"serviceAccountSecretArn" yaml:"serviceAccountSecretArn"`
}

