package awsservicediscovery


// Properties for the private DNS namespace.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_servicediscovery as servicediscovery } from '@aws-cdk/cfn-property-mixins';
//   const propertiesProperty: servicediscovery.CfnPrivateDnsNamespacePropsMixin.PropertiesProperty = {
//     dnsProperties: {
//       soa: {
//         ttl: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicediscovery-privatednsnamespace-properties.html
//
type CfnPrivateDnsNamespacePropsMixin_PropertiesProperty struct {
	// DNS properties for the private DNS namespace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicediscovery-privatednsnamespace-properties.html#cfn-servicediscovery-privatednsnamespace-properties-dnsproperties
	//
	DnsProperties interface{} `field:"optional" json:"dnsProperties" yaml:"dnsProperties"`
}

