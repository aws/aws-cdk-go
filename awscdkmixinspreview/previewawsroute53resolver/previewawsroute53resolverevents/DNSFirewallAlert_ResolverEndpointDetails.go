package previewawsroute53resolverevents


// Type definition for Resolver-endpoint-details.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as route53resolver_events } from '@aws-cdk/mixins-preview/aws-route53resolver';
//   const resolverEndpointDetails: route53resolver_events.DNSFirewallAlert.ResolverEndpointDetails = {
//     id: ['id'],
//   };
//
// Experimental.
type DNSFirewallAlert_ResolverEndpointDetails struct {
	// id property.
	//
	// Specify an array of string values to match this event if the actual value of id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Id *[]*string `field:"optional" json:"id" yaml:"id"`
}

