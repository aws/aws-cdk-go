package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const tlsAuthConfigurationProperty: ses.CfnMailManagerIngressPointPropsMixin.TlsAuthConfigurationProperty = {
//     trustStore: {
//       caContent: 'caContent',
//       crlContent: 'crlContent',
//       kmsKeyArn: 'kmsKeyArn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanageringresspoint-tlsauthconfiguration.html
//
type CfnMailManagerIngressPointPropsMixin_TlsAuthConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanageringresspoint-tlsauthconfiguration.html#cfn-ses-mailmanageringresspoint-tlsauthconfiguration-truststore
	//
	TrustStore interface{} `field:"optional" json:"trustStore" yaml:"trustStore"`
}

